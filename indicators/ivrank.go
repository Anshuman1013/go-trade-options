package indicators

import "takehome-vol-indicators/market"

// IVRank is the IV Rank indicator: where the current ATM IV sits within its
// trailing high/low range over the last `lookback` bars, scaled to 0..100:
//
//	IV Rank = 100 * (iv_now - min) / (max - min)   over the trailing window
//
// Requirements:
//   - STREAMING: Update must do bounded work per bar (maintain a rolling window),
//     not rescan all history ever seen.
//   - WARM-UP: not ready until the window holds `lookback` bars; Value's bool is
//     false until then.
//   - FLAT WINDOW: when max == min, return 50.0 (neutral — no range information).
type IVRank struct {
	lookback int
	buf      []float64
	pos      int
	count    int
}

func NewIVRank(lookback int) *IVRank {
	if lookback < 1 {
		panic("indicators: IV_RANK lookback must be > 0")
	}
	return &IVRank{
		lookback: lookback,
		buf:      make([]float64, lookback),
	}
}

func (r *IVRank) Name() string { return "IV_RANK" }

func (r *IVRank) Update(s market.Snapshot) {
	r.buf[r.pos] = s.ATMIV
	r.pos = (r.pos + 1) % r.lookback
	if r.count < r.lookback {
		r.count++
	}
}

func (r *IVRank) Value() (float64, bool) {
	if r.count < r.lookback {
		return 0, false
	}

	min, max := r.buf[0], r.buf[0]
	for i := 1; i < r.lookback; i++ {
		v := r.buf[i]
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	ivNow := r.buf[(r.pos+r.lookback-1)%r.lookback]
	if max == min {
		return 50.0, true
	}
	return 100 * (ivNow - min) / (max - min), true
}
