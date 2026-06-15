package indicators

import "takehome-vol-indicators/market"

// IVPercentile is the IV Percentile indicator: the fraction of bars in the
// trailing window whose ATM IV was below the current bar's, scaled to 0..100.
//
//	IVP = 100 * count(iv_i < iv_now) / (bars in window)
//
// Conventions: strict less-than for ties; current bar included in denominator.
type IVPercentile struct {
	lookback int
	buf      []float64
	pos      int
	count    int
}

func NewIVPercentile(lookback int) *IVPercentile {
	if lookback < 1 {
		panic("indicators: IV_PERCENTILE lookback must be > 0")
	}
	return &IVPercentile{
		lookback: lookback,
		buf:      make([]float64, lookback),
	}
}

func (p *IVPercentile) Name() string { return "IV_PERCENTILE" }

func (p *IVPercentile) Update(s market.Snapshot) {
	p.buf[p.pos] = s.ATMIV
	p.pos = (p.pos + 1) % p.lookback
	if p.count < p.lookback {
		p.count++
	}
}

func (p *IVPercentile) Value() (float64, bool) {
	if p.count < p.lookback {
		return 0, false
	}

	ivNow := p.buf[(p.pos+p.lookback-1)%p.lookback]
	below := 0
	for i := 0; i < p.lookback; i++ {
		if p.buf[i] < ivNow {
			below++
		}
	}
	return 100 * float64(below) / float64(p.lookback), true
}
