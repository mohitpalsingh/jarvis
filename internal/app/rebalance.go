package app

import (
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// rebalanceTolerance is how far below the domain's retention target an item's
// retrievability may dip at its shifted due date before the move is rejected.
const rebalanceTolerance = 0.02

type proposedShift struct {
	Item   *engine.Item
	From   time.Time
	To     time.Time
	Retain float64 // predicted retrievability at the new due date
}

// Rebalance implements load-aware due shifting: when forecast days exceed the
// daily budget, stable items are nudged to underloaded days — but never past
// their forgetting curve (retrievability must stay within tolerance of the
// domain's retention target). Report-only unless apply is set.
func (a *App) Rebalance(w io.Writer, apply bool) error {
	const horizon = 14
	now := a.Now()
	loc := now.Location()

	dayKey := func(t time.Time) string { return t.In(loc).Format("2006-01-02") }
	keys := make([]string, 0, horizon)
	minutes := map[string]int{}
	dayDate := map[string]time.Time{}
	itemsOn := map[string][]*engine.Item{}
	for i := 0; i < horizon; i++ {
		d := now.AddDate(0, 0, i)
		k := dayKey(d)
		keys = append(keys, k)
		minutes[k] = 0
		dayDate[k] = d
	}
	for _, item := range a.Store.All() {
		if !item.IsSRS() || item.IsDone() || item.Due.IsZero() || item.Reps == 0 {
			continue
		}
		k := dayKey(item.Due)
		if _, ok := minutes[k]; !ok {
			continue
		}
		minutes[k] += estOf(item)
		itemsOn[k] = append(itemsOn[k], item)
	}

	budget := a.Cfg.DailyMinutes
	overBudget := 0
	for _, k := range keys {
		if minutes[k] > budget {
			overBudget++
		}
	}
	if overBudget == 0 {
		fmt.Fprintln(w, "workload already fits your daily budget — nothing to rebalance")
		return nil
	}

	var shifts []proposedShift
	for _, k := range keys {
		if minutes[k] <= budget {
			continue
		}
		day := itemsOn[k]
		// Safest-to-move first: highest current retrievability moves first,
		// newest cards (lowest stability) stay put.
		cands := append([]*engine.Item(nil), day...)
		sort.Slice(cands, func(i, j int) bool {
			ri, _ := a.Sched.Retrievability(cands[i], now)
			rj, _ := a.Sched.Retrievability(cands[j], now)
			return ri > rj
		})
		for _, item := range cands {
			if minutes[k] <= budget {
				break
			}
			target := a.findLandingDay(keys, minutes, dayDate, budget, dayKey(item.Due), item, now)
			if target == "" {
				continue
			}
			rAtTarget, _ := a.Sched.Retrievability(item, dayDate[target])
			from := item.Due
			to := time.Date(dayDate[target].Year(), dayDate[target].Month(), dayDate[target].Day(),
				item.Due.Hour(), item.Due.Minute(), 0, 0, loc)
			shifts = append(shifts, proposedShift{Item: item, From: from, To: to, Retain: rAtTarget})
			minutes[k] -= estOf(item)
			minutes[target] += estOf(item)
		}
	}

	if len(shifts) == 0 {
		fmt.Fprintf(w, " ⚠ %d forecast day(s) exceed your %dm budget, but every item there is too close to forgetting to move safely\n",
			overBudget, budget)
		return nil
	}

	mode := "PROPOSED"
	if apply {
		mode = "APPLIED"
	}
	fmt.Fprintf(w, "REBALANCE %s · %d shift(s) to flatten the next %dd within your %dm budget:\n", mode, len(shifts), horizon, budget)
	appliedCount, failed := 0, 0
	for _, s := range shifts {
		fmt.Fprintf(w, " %s → %s  %dm · %s [%s/%s] · recall %.0f%% at new date\n",
			s.From.Format("Mon Jan 2"), s.To.Format("Mon Jan 2"), estOf(s.Item),
			firstWords(s.Item.Title, 5), s.Item.Domain, s.Item.Type, s.Retain*100)
		if apply {
			item := s.Item
			item.Due = s.To
			if err := a.Store.Save(item); err != nil {
				failed++
				fmt.Fprintf(w, " ⚠ failed to save %q: %v\n", firstWords(item.Title, 4), err)
				continue
			}
			appliedCount++
		}
	}
	stillOver := 0
	for _, k := range keys {
		if minutes[k] > budget {
			stillOver++
		}
	}
	if stillOver > 0 {
		fmt.Fprintf(w, " ⚠ %d day(s) remain over budget — those items are too close to forgetting to move\n", stillOver)
	}
	if apply {
		a.journalSection("rebalance", fmt.Sprintf("shifted %d/%d item(s)", appliedCount, len(shifts)))
	} else {
		fmt.Fprintln(w, "report-only — re-run with 'rebalance apply' to shift these dues")
	}
	return nil
}

// findLandingDay picks the earliest day after the item's current day with
// spare budget whose date keeps predicted retrievability above the domain
// retention floor. Items already at their floor never move.
func (a *App) findLandingDay(keys []string, minutes map[string]int, dayDate map[string]time.Time, budget int, fromKey string, item *engine.Item, now time.Time) string {
	floor := a.Sched.RetentionFor(item.Domain) - rebalanceTolerance
	if r, tracked := a.Sched.Retrievability(item, now); !tracked || r < floor {
		return "" // at or below the forgetting floor today; delay only hurts
	}
	started := false
	for _, k := range keys {
		if k == fromKey {
			started = true
			continue
		}
		if !started || minutes[k]+estOf(item) > budget {
			continue
		}
		if r, _ := a.Sched.Retrievability(item, dayDate[k]); r >= floor {
			return k
		}
		return "" // decay is monotonic: no later day can beat this one
	}
	return ""
}

func estOf(i *engine.Item) int {
	if i.EstMinutes <= 0 {
		return 10
	}
	return i.EstMinutes
}
