# Vol-Aware Indicators

See **[ARCHITECTURE.md](ARCHITECTURE.md)** for data flow, streaming design, no-lookahead timing, conventions, and tradeoffs.

AI prompts used for this submission: [`AGENT_IMPLEMENTATION_PROMPT.md`](AGENT_IMPLEMENTATION_PROMPT.md), [`AGENT_REVIEW_PROMPT.md`](AGENT_REVIEW_PROMPT.md).

## Requirements

- Go 1.22+ (standard library only)

## Run

```bash
go test ./...          # unit + golden + e2e tests
go test -race ./...    # must be clean if you add concurrency
go run ./cmd/backtest  # run the example strategy over the provided data
```

With flags:

```bash
go run ./cmd/backtest -strategy strategies/short_vol.json -ohlc data/ohlc.csv -chain data/chain.csv
```

## Conventions

- **IV Rank flat window** (`max == min`): return **50.0** (neutral midpoint; still `ready=true`)
- **IV Percentile ties:** strict **`<`** — equal IV bars are not counted as below current
- **IV Percentile denominator:** **N** bars in the window, including the current bar

## Layout

```
data/                  underlying OHLC bars + per-bar option-chain snapshots (CSV)
spec/                  the strategy DSL: StrategySpec, Rule, Predicate          [PROVIDED]
engine/
  harness.go           backtest loop — signal-at-close → fill-at-next-open      [PROVIDED]
  position.go          position state machine, P&L                             [PROVIDED]
  evaluator.go         predicate evaluation; resolveOperand wired              [DONE]
indicators/
  indicator.go         the Indicator interface + registry                      [PROVIDED]
  ivrank.go            IV_RANK — ring-buffer streaming implementation            [DONE]
  ivp.go               IV_PERCENTILE — ring-buffer streaming implementation      [DONE]
strategies/
  short_vol.json       example strategy referencing IV_RANK                    [PROVIDED]
cmd/backtest/          CLI that runs a strategy and prints trades + P&L         [PROVIDED]
tools/gendata/         deterministic generator for the data/ CSVs              [PROVIDED]
```

Start by reading `engine/harness.go`, `engine/position.go`, and `spec/` to understand the contracts. Implementation targets: `indicators/ivrank.go`, `indicators/ivp.go`, and `resolveOperand` in `engine/evaluator.go`.
