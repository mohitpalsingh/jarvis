package app

import (
	"fmt"
	"io"

	"jarvis/internal/engine"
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

// prioritize applies event-domain boosts then interleaves the review queue.
// Boosted entries surface first; interleaving keeps practice mixed.
func (a *App) prioritize(snap *engine.Snapshot) {
	if snap == nil || len(snap.Queue) < 2 {
		return
	}
	boost := a.boostDomains()
	if len(boost) == 0 {
		snap.Queue = engine.Interleave(snap.Queue)
		return
	}
	var hot, rest []engine.QueueEntry
	for _, e := range snap.Queue {
		if boost[e.Item.Domain] {
			hot = append(hot, e)
		} else {
			rest = append(rest, e)
		}
	}
	snap.Queue = append(engine.Interleave(hot), engine.Interleave(rest)...)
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
	for i := 0; i < days; i++ {
		key := now.AddDate(0, 0, i).Format("2006-01-02")
		bucket[key] = &DayLoad{Date: key}
		order = append(order, key)
	}
	for _, item := range a.Store.All() {
		if !item.IsSRS() || item.IsDone() || item.Due.IsZero() || item.Reps == 0 {
			continue
		}
		key := item.Due.Format("2006-01-02")
		if b, ok := bucket[key]; ok {
			est := item.EstMinutes
			if est <= 0 {
				est = 10
			}
			b.Minutes += est
			b.Items++
		}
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
