# Architecture — Vol-Aware Indicators

## 1. Overview

This project backtests options vol strategies over historical CSV data. Each bar combines underlying OHLC with an option chain snapshot; `market.BuildSnapshots` derives ATM implied volatility (`ATMIV`) per bar. The strategy DSL references indicators like `IV_RANK`; the evaluator resolves operands, compares predicates, and the harness executes trades with a strict no-lookahead timing contract.

**Data flow:**

```
data/ohlc.csv + data/chain.csv
    → market.BuildSnapshots() → []Snapshot (ATMIV per bar)
    → engine.NewEvaluator(spec) → indicators + resolveOperand
    → engine.Run() → per bar: fill @ open → Update @ close → Enter/Exit → schedule
    → Result { Trades, NetPnL }
```

**Scope implemented:** IV Rank, IV Percentile, DSL operand resolution (`resolveOperand`).

---

## 2. Conventions for Ambiguous Cases

### 2.1 IV Rank — flat window (`max == min`)

**Scenario:** All N bars in the trailing window have identical ATM IV → denominator `(max - min)` is zero.

| Item | Decision |
|------|----------|
| Return value | **50.0** |
| Ready flag | **true** |
| Rationale | When the window has no range, rank is undefined; returning the midpoint (50) is a neutral default that avoids NaN/Inf and does not falsely signal "cheap" (0) or "expensive" (100). |

**Constraint:** Must not return NaN, Inf, or panic (`TestIVRank_FlatWindowDoesNotExplode`).

### 2.2 IV Percentile — tie handling

| Item | Decision |
|------|----------|
| Comparison operator | **Strict `<`** |
| Effect on equal values | Bars with IV equal to the current bar are **not** counted as "below" |
| Rationale | Matches the provided golden tests and the standard interpretation that "below" means strictly lower; ties are ambiguous and strict comparison keeps the count well-defined. |

### 2.3 IV Percentile — denominator

| Item | Decision |
|------|----------|
| Denominator | **N** (full window including current bar) |
| Formula | `100 * count(iv_i < iv_now) / N` |
| Rationale | Matches golden tests; the current bar participates in the percentile as one of N observations in the window. |

---

## 3. Incremental / Streaming Design

Both indicators use the same fixed-size ring buffer pattern.

### 3.1 Data structure

```go
type IVRank struct {
    lookback int
    buf      []float64  // len == lookback, pre-allocated
    pos      int        // next write index
    count    int        // bars seen, caps at lookback
}
```

`IVPercentile` uses an identical layout.

### 3.2 Update algorithm

1. Write `s.ATMIV` into `buf[pos]`.
2. Advance `pos = (pos + 1) % lookback`.
3. Increment `count` if `count < lookback`.

`Update` is O(1) — only one write and index arithmetic.

### 3.3 Value algorithm

1. If `count < lookback` → return `(0, false)`.
2. Scan all `lookback` entries in `buf` (O(N)):
   - **IV Rank:** find min/max; current IV is the most recently written slot `(pos + lookback - 1) % lookback`; compute `100 * (iv_now - min) / (max - min)`, or 50.0 if flat.
   - **IV Percentile:** count entries strictly less than current IV; return `100 * below / lookback`.
3. Return `(value, true)`.

### 3.4 Complexity

| Operation | Time | Space |
|-----------|------|-------|
| `Update` per bar | O(1) | — |
| `Value` | O(N) window scan | — |
| Total memory | — | O(N) fixed ring buffer |

The assignment requires bounded work per bar; scanning the fixed window of size N in `Value()` satisfies this. N is the configured lookback (20 in the example strategy), not total bars processed.

### 3.5 Why not full-history rescan

Storing every bar in a growing slice would make memory O(total bars) and any min/max or count over full history O(total bars) per update. That violates the streaming contract. The ring buffer retains only the last N values; each `Value()` scan is bounded by N regardless of how many bars have been processed.

---

## 4. No Lookahead

### 4.1 Harness bar loop order

Per bar N in `engine.Run`:

1. **Fill** pending order at bar N's **Open** (from signal on bar N-1)
2. **Update** indicators at bar N's **Close** (`d.Update(s)`)
3. **Evaluate** rules at bar N's **Close** (`Enter()` / `Exit()`)
4. If signal → schedule fill for bar N+1's **Open**

### 4.2 What indicators see

Indicators receive only the current bar's `Snapshot` via `Update(s)`. `ATMIV` is derived from that bar's close and chain data. No future bar data is available when computing values or evaluating predicates.

### 4.3 Concrete example

From `TestHarness_FillsAtNextBarOpen`:

```
Bar index:  0    1    2    3    4    5    6    7
Opens:     100  101  102  103  104  105  106  107
```

Entry signal on bar 2 (evaluated at close) → fill at bar 3 open (103). Exit signal on bar 5 → fill at bar 6 open (106). The fill price (103, 106) was unknown when the signal fired on the prior bar.

### 4.4 Verification

- `TestHarness_FillsAtNextBarOpen` passes without modification.
- Indicators only ingest data through the current snapshot; the harness never passes future bars early.

---

## 5. DSL Integration

### 5.1 `resolveOperand` behavior

| Operand type | Returns | Available when |
|--------------|---------|----------------|
| Constant (`Const != nil`) | `*Const` | Always |
| Indicator (`Indicator != ""`) | `ind.Value()` | When indicator `ready == true` |
| Invalid / missing | `(0, false)` | Never fires predicate |

Implementation:

```go
func (e *Evaluator) resolveOperand(op spec.Operand) (float64, bool) {
    if op.Const != nil {
        return *op.Const, true
    }
    if op.Indicator != "" {
        ind, ok := e.inds[op.Indicator]
        if !ok {
            return 0, false
        }
        return ind.Value()
    }
    return 0, false
}
```

### 5.2 Warm-up gating

For the first `lookback - 1` bars, indicators return `ready == false`. `resolveOperand` propagates that as unavailable; `evalPredicate` returns false; no entry or exit signals fire. This prevents trading on partial windows.

---

## 6. Testing

### 6.1 Existing tests (provided)

| Test | Validates |
|------|-----------|
| `TestIVRank_WarmUp` | Not ready before N bars |
| `TestIVRank_GoldenValues` | Exact rank values for lookback=4 |
| `TestIVRank_FlatWindowDoesNotExplode` | No NaN/Inf on flat window |
| `TestIVP_GoldenValues` | Exact IVP values |
| `TestIVP_Bounds` | IVP in [0,100], min → 0 |
| `TestHarness_FillsAtNextBarOpen` | Signal/fill timing |
| `TestExampleStrategy_ProducesDeterministicTrades` | E2E trades + reproducibility |
| `TestIndicators_IncrementalMatchesBatch` | Streaming value == batch recompute (property test) |

### 6.2 What was tested and why

Golden tests lock exact IV Rank and IVP values for a known IV series, covering warm-up, window boundaries, and the IVP strict-less-than convention. The harness test independently validates fill timing. The e2e test runs the real strategy over provided CSV data twice and asserts identical non-zero trades — confirming indicators, operand resolution, and harness integration.

### 6.3 Property test (implemented)

**Incremental == batch recompute** (`TestIndicators_IncrementalMatchesBatch`): for a deterministic pseudo-random IV series, the streaming value after each `Update` must equal an independent batch recompute over the same trailing window. A small value set ({0,10,20,30,40}) makes ties and flat windows frequent, and lookbacks of 1, 2, 3, 5, and 20 are all exercised. This catches off-by-one window or current-bar indexing bugs without relying on hand-picked golden values.

### 6.4 What to test next

- Missing chain data (`ATMIV = 0`) — should indicators skip or fail closed?
- Long-run determinism over 1000+ bars

---

## 7. Tradeoffs & Production Considerations

### 7.1 Time budget tradeoffs

| Choice | Tradeoff |
|--------|----------|
| O(N) ring buffer scan in `Value()` | Simple, correct, easy to audit; sufficient for N=20 |
| Monotonic deque for min/max | O(1) amortized min/max but more complex — deferred stretch goal |
| Separate IV Rank vs IVP implementations | Correct semantics; not a shared formula with different scaling |

### 7.2 Production differences

At scale: larger lookbacks (N=252+) might warrant deque-based min/max; live feeds need handling for missing bars, stale chain snapshots, and clock skew; multiple instruments would require one indicator instance per symbol; fault tolerance would add persistence and replay of indicator state. This codebase is single-threaded and deterministic by design — appropriate for backtest, not live trading without additional infrastructure.

---

## 8. Known Issues & Limitations

| Issue | Impact | Mitigation (future) |
|-------|--------|---------------------|
| `ATMIV = 0` when chain missing | Indicators compute on zero IV | Skip bar or mark indicator not-ready |
| Force-close at dataset end uses final close | End-of-data artifact, not signal-driven | Document; optional "no force close" mode |
| Invalid lookback (≤ 0) | Would divide-by-zero / panic cryptically | Guarded: `spec.Load` rejects `lookback ≤ 0`; `NewIVRank`/`NewIVPercentile` panic with a clear message on direct misuse |
| Map iteration in evaluator | Order does not affect trade logic today | Sort keys if order ever matters |

---

## Appendix: AI Prompts Used

This submission used AI-assisted development. Prompts are versioned in the repo for transparency:

| File | Purpose |
|------|---------|
| [`AGENT_IMPLEMENTATION_PROMPT.md`](AGENT_IMPLEMENTATION_PROMPT.md) | Structured prompt to implement IV Rank, IV Percentile, `resolveOperand`, and documentation |
| [`AGENT_REVIEW_PROMPT.md`](AGENT_REVIEW_PROMPT.md) | Structured prompt for post-implementation audit against assignment requirements |

Implementation followed the scope and conventions defined in `AGENT_IMPLEMENTATION_PROMPT.md`. Validation was performed using `AGENT_REVIEW_PROMPT.md` (tests, race detector, golden values, documentation cross-check).
