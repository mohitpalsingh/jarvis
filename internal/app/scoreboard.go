package app

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func (a *App) Scoreboard(w io.Writer) error {
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err != nil {
		return err
	}

	var srs []store.ReviewEntry
	first := time.Time{}
	for _, e := range entries {
		if e.ItemType.IsSRS() {
			srs = append(srs, e)
		}
		if first.IsZero() || e.At.Before(first) {
			first = e.At
		}
	}
	passed := 0
	for _, e := range srs {
		if e.Grade >= 2 {
			passed++
		}
	}
	recallPct := 0.0
	if len(srs) > 0 {
		recallPct = float64(passed) / float64(len(srs)) * 100
	}

	streak := a.streaks()

	milestonesDone := 0
	var milestoneLines []string
	cadenceBest := 0
	cadenceName := ""
	for _, it := range a.Store.All() {
		switch it.Type {
		case engine.TypeMilestone:
			if it.CompletedAt != nil {
				milestonesDone++
				milestoneLines = append(milestoneLines, " ✔ "+it.Title)
			}
		case engine.TypeCadence:
			if it.Streak > cadenceBest {
				cadenceBest = it.Streak
				cadenceName = it.Title
			}
		}
	}

	fmt.Fprintln(w, "SCOREBOARD")
	tracking := "just started"
	if !first.IsZero() {
		days := int(a.Now().Sub(first).Hours()/24) + 1
		tracking = fmt.Sprintf("%d days", days)
	}
	fmt.Fprintf(w, " tracking %s · %d srs reviews · %.0f%% recall rate\n", tracking, len(srs), recallPct)
	fmt.Fprintf(w, " review streak %dd · longest active cadence %d (%s)\n", streak.ReviewDays, cadenceBest, cadenceName)

	domains := map[string]int{}
	for _, i := range a.Store.All() {
		domains[i.Domain]++
	}
	var parts []string
	for _, d := range []string{"hunt", "math", "dsa", "work", "research"} {
		if domains[d] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", d, domains[d]))
		}
	}
	fmt.Fprintf(w, " open items: %s\n", strings.Join(parts, " · "))

	if milestonesDone > 0 {
		fmt.Fprintf(w, " milestones shipped: %d\n", milestonesDone)
		for _, m := range milestoneLines {
			fmt.Fprintln(w, m)
		}
	} else {
		fmt.Fprintln(w, " milestones shipped: 0 — pick one and date it ('add milestone ...')")
	}

	fs := a.Pipeline.Funnel(a.Now())
	fmt.Fprintf(w, " hunt funnel: %d in flight · %d human replies · %d ats rejects\n", fs.Applied, fs.HumanReply, fs.ATSReject)
	return nil
}
