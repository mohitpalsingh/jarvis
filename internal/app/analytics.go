package app

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/store"
	syncpkg "github.com/mohitpalsingh/jarvis/internal/sync"
)

// FunnelAnalytics renders week-over-week pipeline movement and response
// latency from the append-only event history — the numbers that decide which
// channels deserve your next 5 referrals.
func (a *App) FunnelAnalytics(w io.Writer) error {
	events, err := store.NewLog(a.Cfg.DataDir, "events.jsonl").ReadEvents()
	if err != nil {
		return err
	}
	apps, _ := a.Pipeline.Load()
	now := a.Now()

	fmt.Fprintln(w, "FUNNEL ANALYTICS")
	fmt.Fprintf(w, " pipeline: %d tracked applications\n\n", len(apps))

	byWeek := map[string]map[string]int{}
	var weekKeys []string
	for _, e := range events {
		switch e.Kind {
		case "interview_invite", "ats_reject", "application_ack", "offer":
			wk := e.At.Format("2006-W%V")
			if _, ok := byWeek[wk]; !ok {
				byWeek[wk] = map[string]int{}
				weekKeys = append(weekKeys, wk)
			}
			byWeek[wk][e.Kind]++
		}
	}
	sort.Strings(weekKeys)
	if len(weekKeys) == 0 {
		fmt.Fprintln(w, " no classified pipeline events yet — run 'sync' with Gmail configured")
		return nil
	}

	fmt.Fprintln(w, " weekly movement (last 6 weeks):")
	fmt.Fprintf(w, " %-10s %8s %8s %8s\n", "week", "replies", "rejects", "acks")
	start := len(weekKeys) - 6
	if start < 0 {
		start = 0
	}
	for _, wk := range weekKeys[start:] {
		m := byWeek[wk]
		fmt.Fprintf(w, " %-10s %8d %8d %8d\n", strings.TrimPrefix(wk, "2006-"), m["interview_invite"], m["ats_reject"], m["application_ack"])
	}

	human, rejects := 0, 0
	for _, a2 := range apps {
		switch a2.Status {
		case syncpkg.StatusInterview, syncpkg.StatusOffer:
			human++
		case syncpkg.StatusRejected:
			rejects++
		}
	}
	totalOutcomes := human + rejects
	fmt.Fprintln(w)
	if totalOutcomes > 0 {
		fmt.Fprintf(w, " outcome mix: %.0f%% human-advance · %.0f%% ats-reject (of %d resolved)\n",
			float64(human)/float64(totalOutcomes)*100, float64(rejects)/float64(totalOutcomes)*100, totalOutcomes)
	} else {
		fmt.Fprintln(w, " no resolved outcomes yet")
	}

	latency := responseLatency(apps, now)
	if latency.humanDays > 0 {
		fmt.Fprintf(w, " median days to human reply: %.0f (rejects: %.0f)\n", latency.humanDays, latency.rejectDays)
	}

	var companies []string
	for _, a2 := range apps {
		if a2.Status == syncpkg.StatusInterview || a2.Status == syncpkg.StatusOffer {
			companies = append(companies, a2.Company)
		}
	}
	sort.Strings(companies)
	if len(companies) > 0 {
		fmt.Fprintf(w, " warm channels: %s\n", strings.Join(companies, ", "))
	}
	return nil
}

type latencyStats struct {
	humanDays  float64
	rejectDays float64
}

func responseLatency(apps []syncpkg.Application, now time.Time) latencyStats {
	var humanGaps, rejectGaps []float64
	for _, a := range apps {
		if a.Applied == nil || a.LastSignal == nil {
			continue
		}
		days := a.LastSignal.Sub(*a.Applied).Hours() / 24
		if days < 0 || days > 365 {
			continue
		}
		switch a.Status {
		case syncpkg.StatusInterview, syncpkg.StatusOffer:
			humanGaps = append(humanGaps, days)
		case syncpkg.StatusRejected:
			rejectGaps = append(rejectGaps, days)
		}
	}
	return latencyStats{
		humanDays:  median(humanGaps),
		rejectDays: median(rejectGaps),
	}
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sort.Float64s(xs)
	mid := len(xs) / 2
	if len(xs)%2 == 1 {
		return xs[mid]
	}
	return (xs[mid-1] + xs[mid]) / 2
}
