# Agent Meta-Prompt — Implementation

> **Purpose:** Guide an AI agent to implement the required take-home scope with minimal, surgical changes.  
> **Project:** Delta Exchange — Vol-Aware Indicators (`takehome-vol-indicators`)  
> **Usage:** Copy everything inside the **Agent Instructions** section below into a new Cursor Agent chat.  
> **Companion:** Use [`AGENT_REVIEW_PROMPT.md`](AGENT_REVIEW_PROMPT.md) after implementation for a full audit.

---

## Document Map

| File | Role |
|------|------|
| [`memories.md`](memories.md) | Full project reference (local; gitignored) — read first |
| `AGENT_IMPLEMENTATION_PROMPT.md` | This file — build the features |
| [`AGENT_REVIEW_PROMPT.md`](AGENT_REVIEW_PROMPT.md) | Post-implementation review & validation |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Required deliverable — fill during/after implementation |

---

## Agent Instructions
---

You are implementing the **required scope only** of the Delta Exchange take-home assignment in repo `go-trade-options` (Go module: `takehome-vol-indicators`). Your job is surgical, minimal, production-quality code — not a rewrite.

### STEP 0 — Mandatory context (read before coding)

1. Read **`memories.md`** in the project root end-to-end. It contains architecture, golden values, ambiguous cases, red flags, and file layout. Treat it as source of truth.
2. Read these provided files to match style and contracts:
   - `engine/harness.go` — bar timing (signal @ close N → fill @ open N+1)
   - `engine/evaluator.go` — predicate flow + `resolveOperand` TODO
   - `indicators/indicator.go` — `Indicator` interface
   - `indicators/ivrank.go`, `indicators/ivp.go` — stubs to fill
   - `indicators/ivrank_test.go`, `indicators/ivp_test.go` — golden acceptance criteria
   - `engine/backtest_test.go`, `engine/harness_test.go`
3. Run `go test ./...` once to confirm starting state (IV Rank/IVP golden + e2e fail; harness timing passes).

**Do NOT implement stretch goals** (PCR, monotonic deque, concurrency, new dependencies).

---

### SCOPE — Exactly 3 implementation targets

| # | Feature | File(s) | Done when |
|---|---------|---------|-----------|
| 1 | **IV Rank** indicator | `indicators/ivrank.go` | `go test ./indicators/ -run IVRank` passes |
| 2 | **IV Percentile** indicator | `indicators/ivp.go` | `go test ./indicators/ -run IVP` passes |
| 3 | **DSL operand resolution** | `engine/evaluator.go` → `resolveOperand` only | `go test ./engine/ -run ExampleStrategy` passes + `go run ./cmd/backtest` shows trades |

Also create/fill **`ARCHITECTURE.md`** (required deliverable) and minimally extend **`README.md`**.

---

### FILES — Touch vs do NOT touch

#### MAY edit (minimal changes only)

| File | What to do |
|------|------------|
| `indicators/ivrank.go` | Implement ring buffer + `Update` + `Value` |
| `indicators/ivp.go` | Implement ring buffer + `Update` + `Value` |
| `engine/evaluator.go` | Replace `resolveOperand` stub only (~10 lines) |
| `ARCHITECTURE.md` | Create and fill (see template in this doc) |
| `README.md` | Add link to ARCHITECTURE.md, conventions summary, how to run |

#### DO NOT edit

| File | Reason |
|------|--------|
| `engine/harness.go` | Timing contract is fixed — do not weaken |
| `engine/position.go` | Provided P&L logic |
| `engine/harness_test.go` | Do not "fix" tests by changing harness |
| `spec/spec.go` | DSL types are fixed |
| `market/*` | Data loading is fixed |
| `cmd/backtest/main.go` | CLI wiring is fixed |
| `indicators/indicator.go` | Registry already wired |
| `strategies/short_vol.json` | Example strategy is fixed |
| `data/*` | Provided dataset |
| `go.mod` | Standard library only |

#### Tests — do NOT modify unless absolutely necessary

- Golden tests are acceptance criteria
- Only change tests if you choose a **different IVP convention** AND document + justify in ARCHITECTURE.md

---

### AMBIGUOUS CASES — Decide once, document in ARCHITECTURE.md

| Case | Decision |
|------|----------|
| IV Rank flat window (`max == min`) | Return **50.0**, `ready=true` — no NaN/Inf/panic |
| IVP tie handling | Strict **`<`** |
| IVP denominator | **N** bars including current bar |

---

### FORMULAS & GOLDEN VALUES

**Window:** most recent N bars **up to and including** current bar.  
**Warm-up:** not `ready` until N bars observed; return `(0, false)` until then.

#### IV Rank (lookback=4, series `[10,20,30,40,25,5]`)

| Bar index | Expected rank | Ready |
|-----------|---------------|-------|
| 0–2 | — | false |
| 3 | **100** | true |
| 4 | **25** | true |
| 5 | **0** | true |

#### IV Percentile (same series)

| Bar index | Expected IVP | Ready |
|-----------|--------------|-------|
| 0–2 | — | false |
| 3 | **75** | true |
| 4 | **25** | true |
| 5 | **0** | true |

---

### STREAMING / PERFORMANCE DESIGN

- Fixed-size **ring buffer** per indicator — O(lookback) space
- `Update`: O(1) write + index advance
- `Value`: O(lookback) window scan — acceptable per assignment
- **Never** unbounded `append` or full-history rescan

---

### NO LOOKAHEAD

Harness order per bar: **fill @ open → Update @ close → Enter/Exit → schedule next fill**. Do not modify harness or peek at future bars.

---

### COMMIT STRATEGY

One logical feature per commit. Run tests before each commit.

| Step | Commit message (suggested) |
|------|---------------------------|
| IV Rank | `feat(indicators): implement streaming IV Rank with ring buffer` |
| IV Percentile | `feat(indicators): implement streaming IV Percentile` |
| resolveOperand | `feat(engine): wire indicators into DSL via resolveOperand` |
| ARCHITECTURE.md | `docs: add architecture write-up with conventions and design` |
| README | `docs: extend README with conventions and run instructions` |

**Final validation:**

```bash
go test ./...
go test -race ./...
go run ./cmd/backtest
```

---

### ARCHITECTURE.md — required sections

1. Overview & data flow  
2. Conventions for ambiguous cases  
3. Incremental / streaming design + complexity  
4. No lookahead argument  
5. DSL integration (`resolveOperand`)  
6. Testing strategy  
7. Tradeoffs & production considerations  
8. Known issues & limitations  

---

### SUCCESS CRITERIA CHECKLIST

- [ ] All tests pass (`go test ./...`, `go test -race ./...`)
- [ ] Backtest produces non-zero deterministic trades
- [ ] IV Rank and IVP are genuinely different implementations
- [ ] Ring buffer, bounded memory, no full-history rescan
- [ ] ARCHITECTURE.md complete; README updated
- [ ] Meaningful commit history (not one squashed commit)
- [ ] Only files in "MAY edit" were changed

---

### EXECUTION ORDER

1. Read `memories.md` + contract files  
2. Implement IV Rank → test → commit  
3. Implement IV Percentile → test → commit  
4. Implement `resolveOperand` → test → commit  
5. Write ARCHITECTURE.md → commit  
6. Extend README.md → final test suite → commit  
7. Run [`AGENT_REVIEW_PROMPT.md`](AGENT_REVIEW_PROMPT.md) for audit  

**Execute the full plan without asking for permission between phases.**
