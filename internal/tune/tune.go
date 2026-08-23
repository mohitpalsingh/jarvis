package tune

import (
	"fmt"
	"math"

	"github.com/mohitpalsingh/jarvis/internal/store"
)

const (
	MinReviews     = 20
	MaxStep        = 0.05
	FloorRetention = 0.70
	CeilRetention  = 0.97
)

type Result struct {
	Domain      string
	Reviews     int
	FailRate    float64
	Current     float64
	Recommended float64
	Reason      string
	Skipped     string
}

// Analyze compares empirical recall (share of graded-reviews that were not
// failures) against the requested retention per domain, and recommends a
// bounded adjustment. It is transparent statistics, not model fitting.
func Analyze(entries []store.ReviewEntry, current map[string]float64) []Result {
	type acc struct {
		total, fails int
	}
	byDomain := map[string]*acc{}
	for _, e := range entries {
		if !e.ItemType.IsSRS() {
			continue
		}
		a := byDomain[e.Domain]
		if a == nil {
			a = &acc{}
			byDomain[e.Domain] = a
		}
		a.total++
		if e.Grade == 1 {
			a.fails++
		}
	}

	var out []Result
	for domain, a := range byDomain {
		cur, ok := current[domain]
		if !ok {
			cur = 0.90
		}
		res := Result{
			Domain:   domain,
			Reviews:  a.total,
			Current:  cur,
			FailRate: float64(a.fails) / float64(a.total),
		}
		if a.total < MinReviews {
			res.Skipped = fmt.Sprintf("only %d/%d reviews", a.total, MinReviews)
			res.Recommended = cur
			out = append(out, res)
			continue
		}
		observed := 1 - res.FailRate
		delta := clamp(cur-observed, -MaxStep, MaxStep)
		rec := math.Round(clamp(cur+delta, FloorRetention, CeilRetention)*1000) / 1000
		res.Recommended = rec
		switch {
		case math.Abs(rec-cur) < 0.001:
			res.Reason = "on target"
		case delta > 0:
			res.Reason = fmt.Sprintf("observed recall %.0f%% below %.0f%% target — schedule more often", observed*100, cur*100)
		default:
			res.Reason = fmt.Sprintf("observed recall %.0f%% well above target — relax schedule", observed*100)
		}
		out = append(out, res)
	}
	return out
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
