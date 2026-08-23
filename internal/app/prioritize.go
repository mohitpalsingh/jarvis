package app

import (
	"fmt"
	"io"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// boostDomains collects domains referenced by events within the next 7 days.
func (a *App) boostDomains() map[string]bool {
	events, err := a.PrepEvents.ReadAll()
	if err != nil {
		return nil
	}
	now := a.Now()
	boost := map[string]bool{}
	for _, ev := range events {
		if ev.Done {
			continue
		}
		days := calendarDaysTo(ev.Date, now)
		if days < 0 || days > 7 {
			continue
		}
		for _, d := range ev.Domains {
			boost[d] = true
		}
	}
	return boost
}

// prioritize keeps risk tiers primary (overdue before due-today), applies
// event-domain boosts within each tier, then interleaves for mixed practice.
func (a *App) prioritize(snap *engine.Snapshot) {
	if snap == nil || len(snap.Queue) < 2 {
		return
	}
	now := a.Now()
	var overdue, current []engine.QueueEntry
	for _, e := range snap.Queue {
		if e.Item.Overdue(now) {
			overdue = append(overdue, e)
		} else {
			current = append(current, e)
		}
	}
	boost := a.boostDomains()
	split := func(in []engine.QueueEntry) []engine.QueueEntry {
		if len(boost) == 0 {
			return engine.Interleave(in)
		}
		var hot, rest []engine.QueueEntry
		for _, e := range in {
			if boost[e.Item.Domain] {
				hot = append(hot, e)
			} else {
				rest = append(rest, e)
			}
		}
		return append(engine.Interleave(hot), engine.Interleave(rest)...)
	}
	snap.Queue = append(split(overdue), split(current)...)
}

type DayLoad struct {
	Date    string
	Minutes int
	Items   int
}

// WorkloadForecast sums estimated minutes of srs items by due date for the
// next `days` days, exposing over-budget days before they happen.
func (a *App) WorkloadForecast(days int) []DayLoad {
	now := a.Now()
	bucket := map[string]*DayLoad{}
	order := []string{}
	loc := now.Location()
	for i := 0; i < days; i++ {
		key := now.AddDate(0, 0, i).In(loc).Format("2006-01-02")
		bucket[key] = &DayLoad{Date: key}
		order = append(order, key)
	}
	for _, item := range a.Store.All() {
		if !item.IsSRS() || item.IsDone() || item.Due.IsZero() {
			continue
		}
		dueLocal := item.Due.In(loc)
		key := dueLocal.Format("2006-01-02")
		b, ok := bucket[key]
		if !ok {
			continue
		}
		if item.Reps == 0 && dueLocal.After(now) {
			continue
		}
		est := item.EstMinutes
		if est <= 0 {
			est = 10
		}
		b.Minutes += est
		b.Items++
	}
	out := make([]DayLoad, 0, len(order))
	for _, key := range order {
		out = append(out, *bucket[key])
	}
	return out
}

func (a *App) RenderWorkload(w io.Writer) {
	loads := a.WorkloadForecast(14)
	overBudget := 0
	for _, d := range loads {
		if d.Minutes > a.Cfg.DailyMinutes {
			overBudget++
		}
	}
	if overBudget == 0 {
		return
	}
	fmt.Fprintf(w, "WORKLOAD ⚠ %d of next 14 days exceed your %dm budget:\n", overBudget, a.Cfg.DailyMinutes)
	shown := 0
	for _, d := range loads {
		if d.Minutes <= a.Cfg.DailyMinutes || shown >= 3 {
			continue
		}
		fmt.Fprintf(w, " %s %4dm (%d items)\n", d.Date, d.Minutes, d.Items)
		shown++
	}
}
