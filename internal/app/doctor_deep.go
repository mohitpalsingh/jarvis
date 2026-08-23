package app

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	fsrs "github.com/open-spaced-repetition/go-fsrs"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/optimize"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

// DoctorDeep runs the v0.5 durability audit: item frontmatter schema checks,
// JSONL parse-rate report, cross-file referential checks, FSRS-weights sanity
// re-run against real history, and (with fix) self-heal — unparsable items are
// quarantined, corrupt log lines are dropped with a backup.
func (a *App) DoctorDeep(w io.Writer, fix bool) {
	mode := "report-only (re-run with 'doctor deep --fix' to self-heal)"
	if fix {
		mode = "self-heal ON"
	}
	fmt.Fprintf(w, "deep doctor · %s\n", mode)

	items := a.auditItems(w, fix)
	a.auditLogs(w, fix)
	a.auditReferences(w, items)
	a.weightsSanity(w)

	if a.Store != nil && fix {
		for _, b := range a.Store.BadFiles() {
			a.Store.ForgetBad(b.Path)
		}
	}
}

// auditItems walks every .md under items/ and validates it. Returns the set of
// known good item IDs for referential checks.
func (a *App) auditItems(w io.Writer, fix bool) map[string]bool {
	type finding struct {
		path   string
		reason string
	}
	var bad []finding
	good := map[string]bool{}
	byID := map[string]string{} // id -> first path claiming it
	audited := 0

	root := filepath.Join(a.Cfg.DataDir, "items")
	domains, err := os.ReadDir(root)
	if err != nil {
		fmt.Fprintf(w, " ✗ items: %v\n", err)
		return good
	}
	var quarantined int
	for _, d := range domains {
		if !d.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(root, d.Name()))
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") || strings.HasSuffix(f.Name(), ".tmp.md") {
				continue
			}
			path := filepath.Join(root, d.Name(), f.Name())
			item, err := store.LoadItem(path)
			if err != nil {
				bad = append(bad, finding{path, err.Error()})
				continue
			}
			audited++
			if reason := schemaIssue(item, d.Name()); reason != "" {
				bad = append(bad, finding{path, reason})
				continue
			}
			if prev, dup := byID[item.ID]; dup {
				fmt.Fprintf(w, " ⚠ duplicate id %q: %s also claims it (%s wins)\n", item.ID, prev, path)
				continue
			}
			byID[item.ID] = path
			good[item.ID] = true
		}
	}

	if len(bad) == 0 {
		fmt.Fprintf(w, " ✔ items: %d audited, all clean\n", audited)
		return good
	}
	for _, b := range bad {
		if fix {
			dst, err := store.Quarantine(a.Cfg.DataDir, b.path, b.reason)
			if err != nil {
				fmt.Fprintf(w, " ✗ quarantine %s failed: %v\n", b.path, err)
				continue
			}
			quarantined++
			fmt.Fprintf(w, " ⚕ quarantined %s → %s (%s)\n", filepath.Base(b.path), dst, b.reason)
		} else {
			fmt.Fprintf(w, " ✗ item %s: %s\n", b.path, b.reason)
		}
	}
	if fix && quarantined > 0 {
		fmt.Fprintf(w, " • items: %d healthy · %d quarantined to quarantine/\n", audited, quarantined)
		return good
	}
	fmt.Fprintf(w, " • items: %d healthy · %d problem file(s)", audited-quarantined, len(bad)-quarantined)
	if !fix {
		fmt.Fprint(w, " — run 'doctor deep --fix' to quarantine them\n")
	} else {
		fmt.Fprint(w, "\n")
	}
	return good
}

// schemaIssue returns "" when the item is coherent for its type, otherwise a
// human-readable reason it is malformed.
func schemaIssue(i *engine.Item, domainDir string) string {
	switch {
	case strings.TrimSpace(i.ID) == "":
		return "empty id"
	case i.Title == "":
		return "empty title"
	case i.Domain == "":
		return fmt.Sprintf("empty domain (dir says %q)", domainDir)
	case i.Domain != domainDir:
		return fmt.Sprintf("domain %q does not match directory %q", i.Domain, domainDir)
	case i.CreatedAt.IsZero():
		return "missing created timestamp"
	}
	switch i.Type {
	case engine.TypeRecall, engine.TypeRedo:
		if i.EstMinutes <= 0 {
			return fmt.Sprintf("%s items need est_minutes > 0", i.Type)
		}
	case engine.TypeSLA:
		if i.SLADue == nil && !i.IsDone() {
			return "sla item missing sla_due"
		}
	case engine.TypeCadence:
		if i.PeriodDays <= 0 {
			return "cadence item needs period_days > 0"
		}
	case engine.TypeMilestone:
		if i.TargetDate == nil && !i.IsDone() {
			return "milestone item missing target_date"
		}
	default:
		return fmt.Sprintf("unknown type %q", i.Type)
	}
	return ""
}

// auditLogs reports JSONL parse rates and, with fix, repairs corrupt logs.
func (a *App) auditLogs(w io.Writer, fix bool) {
	for _, name := range []string{"review-log.jsonl", "events.jsonl"} {
		log := store.NewLog(a.Cfg.DataDir, name)
		stats := log.ParseStats()
		switch {
		case stats.Total == 0:
			fmt.Fprintf(w, " ✔ %s: empty (fresh install)\n", name)
		case len(stats.BadLines) == 0:
			fmt.Fprintf(w, " ✔ %s: %d records, 100%% parse rate\n", name, stats.Total)
		default:
			rate := float64(stats.Parsed) / float64(stats.Total) * 100
			fmt.Fprintf(w, " ✗ %s: %d/%d records parse (%.1f%%), bad lines %v\n",
				name, stats.Parsed, stats.Total, rate, stats.BadLines)
			if fix {
				dropped, err := log.Repair(filepath.Join(a.Cfg.DataDir, "quarantine"))
				if err != nil {
					fmt.Fprintf(w, "   repair failed: %v (original preserved)\n", err)
					continue
				}
				fmt.Fprintf(w, " ⚕ repaired %s: dropped %d line(s), backup kept in quarantine/\n", name, dropped)
			}
		}
	}
}

// auditReferences cross-checks append-only history against the live store.
func (a *App) auditReferences(w io.Writer, known map[string]bool) {
	reviews, err := store.NewLog(a.Cfg.DataDir, "review-log.jsonl").ReadReviews()
	if err != nil {
		fmt.Fprintf(w, " ✗ review-log unreadable: %v\n", err)
		return
	}
	unknown := map[string]int{}
	for _, r := range reviews {
		if r.ItemID != "" && !known[r.ItemID] {
			unknown[r.ItemID]++
		}
	}
	if len(unknown) == 0 {
		fmt.Fprintf(w, " ✔ references: every review-log entry resolves to a live item\n")
		return
	}
	ids := make([]string, 0, len(unknown))
	for id := range unknown {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	const maxShown = 5
	shown := ids
	if len(shown) > maxShown {
		shown = ids[:maxShown]
	}
	fmt.Fprintf(w, " ⚠ references: %d review-log entr(ies) point at unknown items (deleted or renamed?): %s",
		len(unknown), strings.Join(shown, ", "))
	if len(ids) > maxShown {
		fmt.Fprintf(w, " … + %d more", len(ids)-maxShown)
	}
	fmt.Fprintf(w, "\n   these rows stay in history (append-only) but are skipped by the optimizer\n")
}

// weightsSanity re-scores saved FSRS weights against the full review history.
// Fitted weights that no longer beat defaults get flagged loudly. Covers the
// global fit plus every per-domain fit file in state/.
func (a *App) weightsSanity(w io.Writer) {
	any := false
	if _, err := os.Stat(a.weightsPath()); err == nil {
		any = true
		a.weightsSanityFor(w, "", a.historyForOptimize())
	}
	domainFits, _ := filepath.Glob(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights-*.json"))
	for _, path := range domainFits {
		base := filepath.Base(path)
		domain := strings.TrimSuffix(strings.TrimPrefix(base, "fsrs-weights-"), ".json")
		hist := a.historyForOptimizeDomain(domain)
		if len(hist) == 0 {
			fmt.Fprintf(w, " ⚠ weights[%s]: fit exists but no %s-domain history to check against\n", domain, domain)
			continue
		}
		any = true
		a.weightsSanityFor(w, domain, hist)
	}
	if !any {
		fmt.Fprintf(w, " ✔ weights: defaults in use (no fitted weights files)\n")
	}
}

func (a *App) weightsSanityFor(w io.Writer, domain string, items []optimize.ItemReviews) {
	label := "weights"
	path := a.weightsPath()
	if domain != "" {
		label = fmt.Sprintf("weights[%s]", domain)
		path = a.weightsPathFor(domain)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var wf weightsFile
	if json.Unmarshal(raw, &wf) != nil || len(wf.Weights) != 17 {
		fmt.Fprintf(w, " ✗ %s: %s is corrupt — ignored at load; delete or re-run optimize\n", label, filepath.Base(path))
		return
	}
	if len(items) == 0 {
		fmt.Fprintf(w, " ⚠ %s: fitted weights exist but no SRS history to sanity-check against\n", label)
		return
	}
	var w17 fsrs.Weights
	copy(w17[:], wf.Weights)
	retention := a.effectiveRetention()["math"]
	if r, ok := a.effectiveRetention()[domain]; domain != "" && ok && r > 0 {
		retention = r
	}
	if retention == 0 {
		retention = 0.9
	}
	savedLoss, n := optimize.Loss(items, w17, retention)
	defLoss, _ := optimize.Loss(items, fsrs.DefaultWeights(), retention)
	if n < optimize.MinPoints {
		fmt.Fprintf(w, " ⚠ %s: fitted %.4f on %d points — below the %d-point confidence floor, treat as provisional\n",
			label, savedLoss, n, optimize.MinPoints)
		return
	}
	if math.IsNaN(savedLoss) || math.IsNaN(defLoss) || savedLoss > defLoss {
		fmt.Fprintf(w, " ✗ %s: fitted weights score WORSE than defaults now (%.4f vs %.4f on %d points)\n", label, savedLoss, defLoss, n)
		fmt.Fprintf(w, "   fix: delete %s or re-run 'optimize'\n", strings.TrimPrefix(path, a.Cfg.DataDir+"/"))
		return
	}
	gain := (1 - savedLoss/defLoss) * 100
	fmt.Fprintf(w, " ✔ %s: fitted weights beat defaults by %.1f%% (%.4f vs %.4f on %d points)\n", label, gain, savedLoss, defLoss, n)
}

// historyForOptimize groups the review log into per-item chronological chains,
// mirroring what Optimize consumes. Empty domain = all domains pooled.
func (a *App) historyForOptimize() []optimize.ItemReviews {
	return a.historyForOptimizeDomain("")
}

func (a *App) historyForOptimizeDomain(domain string) []optimize.ItemReviews {
	entries, err := store.NewLog(a.Cfg.DataDir, "review-log.jsonl").ReadReviews()
	if err != nil {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	byItem := map[string][]optimize.ReviewStep{}
	var order []string
	for _, e := range entries {
		if !e.ItemType.IsSRS() {
			continue
		}
		if domain != "" && e.Domain != domain {
			continue
		}
		if _, seen := byItem[e.ItemID]; !seen {
			order = append(order, e.ItemID)
		}
		byItem[e.ItemID] = append(byItem[e.ItemID], optimize.ReviewStep{At: e.At, Grade: e.Grade})
	}
	out := make([]optimize.ItemReviews, 0, len(byItem))
	for _, id := range order {
		out = append(out, optimize.ItemReviews{ID: id, Steps: byItem[id]})
	}
	return out
}
