package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"jarvis/internal/store"
	"jarvis/internal/tune"
)

func (a *App) tuningPath() string {
	return filepath.Join(a.Cfg.DataDir, "state", "tuning.json")
}

func (a *App) effectiveRetention() map[string]float64 {
	out := map[string]float64{}
	for d, r := range a.Cfg.Retention {
		out[d] = r
	}
	raw, err := os.ReadFile(a.tuningPath())
	if err != nil {
		return out
	}
	var overrides map[string]float64
	if err := json.Unmarshal(raw, &overrides); err == nil {
		for d, r := range overrides {
			out[d] = r
		}
	}
	return out
}

func (a *App) Tune(apply bool, w io.Writer) error {
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err != nil || len(entries) == 0 {
		fmt.Fprintln(w, "no review history yet — tune needs graded sessions to work with")
		return nil
	}
	results := tune.Analyze(entries, a.Cfg.Retention)
	if len(results) == 0 {
		fmt.Fprintln(w, "no srs reviews logged yet")
		return nil
	}
	fmt.Fprintf(w, "RETENTION TUNING · %d reviews analyzed\n\n", len(entries))
	fmt.Fprintf(w, " %-10s %7s %8s %8s %8s  %s\n", "domain", "reviews", "fail%", "current", "suggest", "note")
	anyChange := false
	for _, res := range results {
		note := res.Reason
		if res.Skipped != "" {
			note = "need ≥" + fmt.Sprint(tune.MinReviews) + " (" + res.Skipped + ")"
		}
		fmt.Fprintf(w, " %-10s %7d %8.0f %8.2f %8.2f  %s\n",
			res.Domain, res.Reviews, res.FailRate*100, res.Current, res.Recommended, note)
		if res.Skipped == "" && res.Recommended != res.Current {
			anyChange = true
		}
	}

	if !apply {
		if anyChange {
			fmt.Fprintf(w, "\nrun 'tune apply' to persist recommendations\n")
		}
		return nil
	}

	applied := map[string]float64{}
	existing := map[string]float64{}
	if raw, err := os.ReadFile(a.tuningPath()); err == nil {
		json.Unmarshal(raw, &existing)
	}
	for _, res := range results {
		if res.Skipped == "" && res.Recommended != res.Current {
			existing[res.Domain] = res.Recommended
			applied[res.Domain] = res.Recommended
		}
	}
	if len(applied) == 0 {
		fmt.Fprintln(w, "\nnothing to apply — all domains on target")
		return nil
	}
	b, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.tuningPath()), 0o755); err != nil {
		return err
	}
	tmp := a.tuningPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.tuningPath()); err != nil {
		return err
	}
	for d, r := range applied {
		fmt.Fprintf(w, "applied: %s → %.2f (takes effect next launch)\n", d, r)
	}
	a.journalSection("tune", fmt.Sprintf("applied retention for %d domains", len(applied)))
	return nil
}
