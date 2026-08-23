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

	"github.com/mohitpalsingh/jarvis/internal/optimize"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

type weightsFile struct {
	Weights []float64 `json:"weights"`
	Scored  int       `json:"scored_points"`
	Initial float64   `json:"initial_loss"`
	Final   float64   `json:"final_loss"`
	Trained time.Time `json:"trained_at"`
}

func (a *App) weightsPath() string {
	return a.weightsPathFor("")
}

// weightsPathFor targets the global fit ("") or one domain's fit.
func (a *App) weightsPathFor(domain string) string {
	name := "fsrs-weights.json"
	if domain != "" {
		name = fmt.Sprintf("fsrs-weights-%s.json", domain)
	}
	return filepath.Join(a.Cfg.DataDir, "state", name)
}

// parseWeightsFile validates raw weights-file bytes; corrupt or out-of-bounds
// files are rejected wholesale (never partially applied).
func parseWeightsFile(raw []byte) (fsrs.Weights, bool) {
	var wf weightsFile
	if json.Unmarshal(raw, &wf) != nil || len(wf.Weights) != 17 {
		return fsrs.Weights{}, false
	}
	var w fsrs.Weights
	for i, v := range wf.Weights {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < optimize.WeightBounds[i][0] || v > optimize.WeightBounds[i][1] {
			return fsrs.Weights{}, false
		}
		w[i] = v
	}
	return w, true
}

func (a *App) loadWeights() {
	if raw, err := os.ReadFile(a.weightsPath()); err == nil {
		if w, ok := parseWeightsFile(raw); ok {
			a.Sched.SetWeights(w)
		} else {
			fmt.Fprintf(os.Stderr, "jarvis: ignoring corrupt fsrs-weights.json (out of range or malformed)\n")
		}
	}
	for domain := range a.Cfg.Retention {
		raw, err := os.ReadFile(a.weightsPathFor(domain))
		if err != nil {
			continue
		}
		if w, ok := parseWeightsFile(raw); ok {
			a.Sched.SetDomainWeights(domain, w)
		} else {
			fmt.Fprintf(os.Stderr, "jarvis: ignoring corrupt fsrs-weights-%s.json\n", domain)
		}
	}
}

func (a *App) Optimize(w io.Writer, domain string) error {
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
		if domain != "" && e.Domain != domain {
			continue
		}
		byItem[e.ItemID] = append(byItem[e.ItemID], optimize.ReviewStep{At: e.At, Grade: e.Grade})
	}
	items := make([]optimize.ItemReviews, 0, len(byItem))
	for id, steps := range byItem {
		items = append(items, optimize.ItemReviews{ID: id, Steps: steps})
	}

	retention := a.effectiveRetention()["math"]
	if domain != "" {
		if r, ok := a.effectiveRetention()[domain]; ok && r > 0 {
			retention = r
		}
	}
	if retention == 0 {
		retention = 0.9
	}
	scope := "all domains pooled"
	if domain != "" {
		scope = fmt.Sprintf("domain %s only", domain)
	}
	fmt.Fprintf(w, "optimizing FSRS weights over %d items · %s · retention target %.2f governs future scheduling\n",
		len(items), scope, retention)
	fmt.Fprintln(w, "this runs an expectation-maximization loop locally; nothing is sent anywhere")

	res, err := optimize.Optimize(items, retention, nil)
	if err != nil {
		fmt.Fprintf(w, "not optimizing yet: %v\n", err)
		fmt.Fprintf(w, "keep grading — the optimizer unlocks automatically as history grows\n")
		return nil
	}
	improved := (1 - res.FinalLoss/res.InitialLoss) * 100
	fmt.Fprintf(w, "initial loss %.4f → final %.4f (%.1f%% better, %d iterations over %d EM rounds, %d scored reviews)\n",
		res.InitialLoss, res.FinalLoss, improved, res.Iterations, res.Rounds, res.ScoredPoints)

	if res.FinalLoss > res.InitialLoss*optimize.MinImprovement {
		fmt.Fprintln(w, "improvement below threshold — keeping current weights")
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
	path := a.weightsPathFor(domain)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	target := "state/fsrs-weights.json"
	if domain != "" {
		target = fmt.Sprintf("%s (applies only to %s items)", filepath.Base(path), domain)
	}
	fmt.Fprintf(w, "saved to %s — active from your next jarvis session\n", target)
	a.journalSection("optimize", fmt.Sprintf("%s: loss %.4f→%.4f on %d points", scope, res.InitialLoss, res.FinalLoss, res.ScoredPoints))
	return nil
}
