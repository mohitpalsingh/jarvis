package app

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"

	"jarvis/internal/optimize"
	"jarvis/internal/store"
)

type weightsFile struct {
	Weights []float64 `json:"weights"`
	Scored  int       `json:"scored_points"`
	Initial float64   `json:"initial_loss"`
	Final   float64   `json:"final_loss"`
	Trained time.Time `json:"trained_at"`
}

func (a *App) weightsPath() string {
	return filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights.json")
}

func (a *App) loadWeights() {
	raw, err := os.ReadFile(a.weightsPath())
	if err != nil {
		return
	}
	var wf weightsFile
	if json.Unmarshal(raw, &wf) != nil || len(wf.Weights) != 17 {
		return
	}
	for i, v := range wf.Weights {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < optimize.WeightBounds[i][0] || v > optimize.WeightBounds[i][1] {
			fmt.Fprintf(os.Stderr, "jarvis: ignoring corrupt fsrs-weights.json (w[%d]=%v out of range)\n", i, v)
			return
		}
	}
	var w fsrs.Weights
	copy(w[:], wf.Weights)
	a.Sched.SetWeights(w)
}

func (a *App) Optimize(w io.Writer) error {
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err != nil {
		return fmt.Errorf("reading review log: %w", err)
	}
	if len(entries) == 0 {
		fmt.Fprintln(w, "no review history — grade some sessions first")
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })

	byItem := map[string][]optimize.ReviewStep{}
	for _, e := range entries {
		if !e.ItemType.IsSRS() {
			continue
		}
		byItem[e.ItemID] = append(byItem[e.ItemID], optimize.ReviewStep{At: e.At, Grade: e.Grade})
	}
	items := make([]optimize.ItemReviews, 0, len(byItem))
	for id, steps := range byItem {
		items = append(items, optimize.ItemReviews{ID: id, Steps: steps})
	}

	retention := a.effectiveRetention()["math"]
	if retention == 0 {
		retention = 0.9
	}
	fmt.Fprintf(w, "optimizing FSRS weights over %d items · grading outcomes from your history (retention target %.2f governs future scheduling)\n", len(items), retention)
	fmt.Fprintln(w, "this runs ~30 gradient iterations locally; nothing is sent anywhere")

	res, err := optimize.Optimize(items, retention, nil)
	if err != nil {
		fmt.Fprintf(w, "not optimizing yet: %v\n", err)
		fmt.Fprintf(w, "keep grading — the optimizer unlocks automatically as history grows\n")
		return nil
	}
	improved := (1 - res.FinalLoss/res.InitialLoss) * 100
	fmt.Fprintf(w, "initial loss %.4f → final %.4f (%.1f%% better, %d iterations, %d scored reviews)\n",
		res.InitialLoss, res.FinalLoss, improved, res.Iterations, res.ScoredPoints)

	if res.FinalLoss > res.InitialLoss*optimize.MinImprovement {
		fmt.Fprintln(w, "improvement below threshold — keeping default weights")
		return nil
	}

	wf := weightsFile{
		Weights: res.Weights[:], Scored: res.ScoredPoints,
		Initial: res.InitialLoss, Final: res.FinalLoss, Trained: a.Now(),
	}
	b, err := json.MarshalIndent(wf, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.weightsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.weightsPath()); err != nil {
		return err
	}
	fmt.Fprintln(w, "saved to state/fsrs-weights.json — active from your next jarvis session")
	a.journalSection("optimize", fmt.Sprintf("loss %.4f→%.4f on %d points", res.InitialLoss, res.FinalLoss, res.ScoredPoints))
	return nil
}
