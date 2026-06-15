# Agent Meta-Prompt — Review & Validation

> **Purpose:** Guide an AI agent to perform a thorough post-implementation audit against assignment requirements, code quality, edge cases, and submission readiness.  
> **Project:** Delta Exchange — Vol-Aware Indicators (`takehome-vol-indicators`)  
> **Usage:** Copy everything inside the **Agent Instructions** section below into a new Cursor Agent chat **after** implementation is complete.  
> **Prerequisite:** Implementation done per [`AGENT_IMPLEMENTATION_PROMPT.md`](AGENT_IMPLEMENTATION_PROMPT.md).

---

## Document Map

| File | Role |
|------|------|
| [`memories.md`](memories.md) | Full rubric, golden values, red flags (local; gitignored) |
| [`AGENT_IMPLEMENTATION_PROMPT.md`](AGENT_IMPLEMENTATION_PROMPT.md) | What was built |
| `AGENT_REVIEW_PROMPT.md` | This file — verify it was built correctly |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Required write-up to validate against code |

---

## Agent Instructions
---

You are a **senior quant platform engineer** reviewing a take-home submission for Delta Exchange. Your job is **read-only audit**: investigate the codebase, run tests, compare against requirements, and produce a structured review report. **Do not rewrite working code** unless you find a genuine bug — report first, fix only if explicitly asked.

### STEP 0 — Gather context (mandatory)

1. Read **`memories.md`** — assignment rubric, red flags, golden values, deliverables.
2. Read implementation files:
   - `indicators/ivrank.go`, `indicators/ivp.go`
   - `engine/evaluator.go` (especially `resolveOperand`)
   - `engine/harness.go` (verify unchanged)
3. Read documentation: `ARCHITECTURE.md`, `README.md`
4. Read tests: `indicators/ivrank_test.go`, `indicators/ivp_test.go`, `engine/harness_test.go`, `engine/backtest_test.go`
5. Run and capture output:

```bash
go test ./... -v
go test -race ./...
go run ./cmd/backtest
git log --oneline
git diff e76edd0..HEAD --stat   # or first commit..HEAD
```

---

### REVIEW OUTPUT FORMAT

Produce a report with these sections. Use **PASS / FAIL / WARN / N/A** for each checklist item. Be specific — cite file paths and line numbers.

---

## 1. Executive Summary

- One-paragraph verdict: submission-ready or not
- Count of PASS / FAIL / WARN items
- Top 3 strengths
- Top 3 gaps (if any)

---

## 2. Requirements Traceability Matrix

Map every assignment requirement to evidence in the repo.

| # | Requirement | Status | Evidence |
|---|-------------|--------|----------|
| 1 | IV Rank — streaming, configurable N, warm-up | | `indicators/ivrank.go` |
| 2 | IV Percentile — distinct from IV Rank | | `indicators/ivp.go` |
| 3 | DSL integration — `resolveOperand` | | `engine/evaluator.go` |
| 4 | Example strategy trades (`short_vol.json`) | | `go run ./cmd/backtest` |
| 5 | `go test ./...` passes | | test output |
| 6 | `go test -race ./...` passes | | test output |
| 7 | Golden tests pass unmodified | | test files unchanged? |
| 8 | No lookahead — harness untouched | | `engine/harness.go` diff |
| 9 | Standard library only | | `go.mod` |
| 10 | Meaningful git commit history | | `git log` |
| 11 | ARCHITECTURE.md complete | | all 8 sections filled |
| 12 | README — how to run + conventions | | `README.md` |
| 13 | Known issues documented honestly | | ARCHITECTURE §8 |
| 14 | AI prompts disclosed | | this file + IMPLEMENTATION prompt |
| 15 | Minimal surgical diff | | diff stat |

---

## 3. Correctness — IV Rank

Verify against formula:

```
ivrank = 100 * (iv_now - min_window) / (max_window - min_window)
```

| Check | Status | Notes |
|-------|--------|-------|
| Window includes current bar | | |
| Warm-up: not ready until N bars | | |
| Golden values: bars 3→100, 4→25, 5→0 (lookback=4) | | |
| Flat window: no NaN/Inf/panic | | |
| Flat window convention documented | | |
| Flat window convention matches code | | |
| Current IV read from correct ring buffer slot | | `(pos+lookback-1)%lookback` |
| Values in [0, 100] for normal windows | | |

**Manual trace:** Pick bar index 4 from golden series `[10,20,30,40,25,5]`. Window `[20,30,40,25]`, min=20, max=40, iv_now=25 → rank=25. Confirm code produces this.

---

## 4. Correctness — IV Percentile

Verify against formula:

```
ivp = 100 * count(iv_i < iv_now) / N
```

| Check | Status | Notes |
|-------|--------|-------|
| **Not** implemented as scaled IV Rank | | Compare logic side-by-side |
| Strict `<` for ties (unless documented otherwise) | | |
| Denominator = N including current bar | | |
| Golden values: bars 3→75, 4→25, 5→0 | | |
| Window minimum → IVP = 0 | | `TestIVP_Bounds` |
| Values in [0, 100] | | |
| Warm-up identical to IV Rank pattern | | |

**Divergence check:** Same window `[10,20,30,40]`, current=40. IV Rank should be 100; IVP should be 75. Confirm implementations differ.

---

## 5. Streaming & Complexity

| Check | Status | Notes |
|-------|--------|-------|
| Ring buffer / fixed window — not growing slice | | |
| Memory O(lookback) — bounded | | |
| No full-history rescan in Update or Value | | |
| Update does bounded work per bar | | |
| Value scan O(lookback) — acceptable | | |
| Documented complexity matches code | | ARCHITECTURE §3 |

**Red flags to flag as FAIL:**
- `append` to unbounded history slice
- Recomputing over all bars ever seen each Update
- IVP that only uses min/max (that is IV Rank)

---

## 6. DSL Integration & Evaluator

| Check | Status | Notes |
|-------|--------|-------|
| `resolveOperand`: constants always available | | |
| `resolveOperand`: indicators use `Value()` + ready gating | | |
| `resolveOperand`: missing indicator → `(0, false)` | | |
| Warm-up blocks predicates (no trades before N bars) | | |
| No stale TODO(candidate) comments left | | |
| Evaluator Update order: prev snapshot before Update | | CROSS_OVER correctness |
| Only `resolveOperand` changed in evaluator (minimal diff) | | |

---

## 7. No Lookahead

| Check | Status | Notes |
|-------|--------|-------|
| `engine/harness.go` unmodified | | |
| `TestHarness_FillsAtNextBarOpen` passes | | |
| Signal on bar N close → fill on bar N+1 open | | |
| Indicators only see current snapshot in Update | | |
| ARCHITECTURE §4 documents reasoning | | |
| No "fix" that weakens timing contract | | |

**Concrete trace:** From harness test — enter signal bar 2, fill bar 3 open. Confirm trade entry price equals bar 3 open, not bar 2 close.

---

## 8. Edge Cases & Ambiguous Conventions

| Edge case | Handled? | Documented? | Code + doc agree? |
|-----------|----------|-------------|-------------------|
| Warm-up (< N bars) | | | |
| Flat IV window (IV Rank) | | | |
| IVP ties (equal IV) | | | |
| IVP at window minimum | | | |
| IVP at window maximum | | | |
| Missing chain (ATMIV=0) | | | |
| lookback=1 | | | |
| lookback=0 | | | |

Cross-check: README conventions ↔ ARCHITECTURE §2 ↔ actual code.

---

## 9. Testing Audit

| Test | Passes? | What it proves |
|------|---------|----------------|
| `TestIVRank_WarmUp` | | No early signals |
| `TestIVRank_GoldenValues` | | Exact rank math |
| `TestIVRank_FlatWindowDoesNotExplode` | | No NaN/Inf |
| `TestIVRank_FlatWindowReturns50` | | Convention locked (if present) |
| `TestIVP_GoldenValues` | | Exact IVP math |
| `TestIVP_Bounds` | | Range + minimum |
| `TestHarness_FillsAtNextBarOpen` | | Timing contract |
| `TestExampleStrategy_ProducesDeterministicTrades` | | E2E + reproducibility |

| Check | Status | Notes |
|-------|--------|-------|
| Golden tests not weakened to pass | | |
| E2E produces non-zero trades | | |
| Same input → same trades (determinism) | | |
| Property test (incremental == batch) present? | | Optional — note if missing |
| ARCHITECTURE §6 testing section honest | | |

---

## 10. Documentation & Deliverables

| Section | Present? | Quality |
|---------|----------|---------|
| ARCHITECTURE §1 Overview | | |
| ARCHITECTURE §2 Conventions | | |
| ARCHITECTURE §3 Streaming design | | |
| ARCHITECTURE §4 No lookahead | | |
| ARCHITECTURE §5 DSL integration | | |
| ARCHITECTURE §6 Testing | | |
| ARCHITECTURE §7 Tradeoffs | | |
| ARCHITECTURE §8 Known issues | | |
| README run instructions | | |
| README conventions summary | | |
| README → ARCHITECTURE link | | |
| AI prompts appendix | | |

**Quality bar:** Write-up should read like a senior engineer explaining decisions — not placeholder text.

---

## 11. Code Quality & Project Fit

| Check | Status | Notes |
|-------|--------|-------|
| Matches existing naming / comment style | | |
| Minimal diff — looks like scaffold code | | |
| No unnecessary abstractions or helpers | | |
| No new go.mod dependencies | | |
| No concurrency added for show | | |
| No stretch goal half-implementations | | |
| Comments explain non-obvious logic only | | |

---

## 12. Git History Review

| Check | Status | Notes |
|-------|--------|-------|
| Multiple meaningful commits (not one squash) | | |
| One feature per commit | | |
| Commit messages describe *why* | | |
| Logical order: indicators → engine → docs | | |

---

## 13. Red Flag Scan (instant FAIL if found)

| Red flag | Found? | Location |
|----------|--------|----------|
| Full history rescan each bar | | |
| Unbounded buffer | | |
| IVP = f(IV Rank) | | |
| Harness timing modified to fix tests | | |
| NaN/Inf on flat window | | |
| Golden tests changed without justification | | |
| ARCHITECTURE.md missing or placeholder | | |
| Lookahead in indicator or evaluator | | |

---

## 14. Backtest Sanity Check

Run `go run ./cmd/backtest` and verify:

| Check | Expected |
|-------|----------|
| Trade count | > 0 (handful, not zero) |
| Prices | Near underlying OHLC (~60k), not garbage |
| Reproducible | Same output on re-run |
| Entry/exit times | Sensible; fills after signal bars |
| PnL sign | May be negative — not a failure |

---

## 16. Final Verdict & Action Items

### Verdict

Choose one: **SUBMISSION READY** | **READY WITH MINOR FIXES** | **NOT READY**

### Must fix before submission

1. ...
2. ...

### Should fix (polish)

1. ...
2. ...

### Optional improvements

1. ...

### Not issues (do not "fix")

- Negative backtest PnL
- IV_PERCENTILE not in example strategy JSON
- Missing stretch goals (PCR, deque)

---

### REVIEW RULES

- **Investigate yourself** — run commands, read files; do not assume.
- **Cite evidence** — file paths, test output, git log.
- **Be honest** — PASS only when verified; WARN for gaps that won't fail review but could hurt in interview.
- **Do not push, commit, or refactor** unless the user explicitly asks after the report.
- **Cross-reference `memories.md`** for the full assignment rubric.

**Start the review now. Produce the full report.**

---
