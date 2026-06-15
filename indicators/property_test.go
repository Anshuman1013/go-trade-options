package indicators

import (
	"math/rand"
	"testing"
)

// batchIVRank recomputes IV Rank from scratch over a trailing window (the
// current bar is the last element), mirroring the documented conventions:
// flat window (max == min) returns the neutral midpoint 50.
func batchIVRank(window []float64) float64 {
	min, max := window[0], window[0]
	for _, v := range window {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	now := window[len(window)-1]
	if max == min {
		return 50
	}
	return 100 * (now - min) / (max - min)
}

// batchIVP recomputes IV Percentile from scratch over a trailing window using
// the documented conventions: strict less-than, current bar in the denominator.
func batchIVP(window []float64) float64 {
	now := window[len(window)-1]
	below := 0
	for _, v := range window {
		if v < now {
			below++
		}
	}
	return 100 * float64(below) / float64(len(window))
}

// TestIndicators_IncrementalMatchesBatch is a property test: for a deterministic
// pseudo-random IV series, the streaming value after each Update must equal a
// naive batch recompute over the same trailing window. A small value set is used
// so ties and flat windows occur often, exercising the edge-case conventions.
// This catches off-by-one window or current-bar indexing bugs without relying on
// hand-picked golden values.
func TestIndicators_IncrementalMatchesBatch(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	const bars = 300
	ivs := make([]float64, bars)
	for i := range ivs {
		ivs[i] = float64(rng.Intn(5)) * 10 // {0,10,20,30,40} → frequent ties/flat windows
	}

	for _, lookback := range []int{1, 2, 3, 5, 20} {
		snaps := snapsFromIV(ivs...)
		rank := NewIVRank(lookback)
		ivp := NewIVPercentile(lookback)

		for i, s := range snaps {
			rank.Update(s)
			ivp.Update(s)

			rv, rok := rank.Value()
			pv, pok := ivp.Value()

			ready := i+1 >= lookback
			if rok != ready || pok != ready {
				t.Fatalf("lookback=%d bar=%d readiness mismatch: rank=%v ivp=%v want ready=%v", lookback, i, rok, pok, ready)
			}
			if !ready {
				continue
			}

			window := ivs[i-lookback+1 : i+1]
			if want := batchIVRank(window); !approx(rv, want) {
				t.Errorf("lookback=%d bar=%d: IV Rank incremental=%v, batch=%v", lookback, i, rv, want)
			}
			if want := batchIVP(window); !approx(pv, want) {
				t.Errorf("lookback=%d bar=%d: IVP incremental=%v, batch=%v", lookback, i, pv, want)
			}
		}
	}
}
