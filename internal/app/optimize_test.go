package app

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func TestOptimizePersistsAndLoads(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	base := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)

	for item := 0; item < 60; item++ {
		params := fsrs.DefaultParam()
		card := fsrs.NewCard()
		at := base.Add(time.Duration(item) * time.Hour)
		for step := 0; step < 4; step++ {
			grade := 3
			if (item+step)%4 == 0 {
				grade = 1
			}
			log.Append(store.ReviewEntry{
				At: at, ItemID: "it" + strconv.Itoa(item), ItemType: engine.TypeRedo,
				Domain: "dsa", Grade: grade, Stability: card.Stability,
			})
			info := params.Repeat(card, at)
			card = info[fsrs.Rating(grade)].Card
			at = at.Add(time.Duration(8+(item*7+step*13+3)%25) * 24 * time.Hour)
		}
	}

	var buf bytes.Buffer
	if err := a.Optimize(&buf, ""); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "optimizing FSRS weights") && !strings.Contains(out, "not optimizing yet") {
		t.Errorf("unexpected output:\n%s", out)
	}

	if strings.Contains(out, "saved to state/fsrs-weights.json") {
		if _, err := os.ReadFile(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights.json")); err != nil {
			t.Fatal(err)
		}
		a.FileLock.Release()
		a2, err := New(a.Cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer a2.FileLock.Release()
		if !a2.Sched.HasCustomWeights() {
			t.Error("custom weights not loaded on restart")
		}
	}
}

func TestLoadWeightsIgnoresCorruptFile(t *testing.T) {
	a := newTestApp(t)
	os.MkdirAll(a.Cfg.DataDir+"/state", 0o755)
	os.WriteFile(a.Cfg.DataDir+"/state/fsrs-weights.json", []byte("{bogus"), 0o644)
	a.loadWeights()
	if a.Sched.HasCustomWeights() {
		t.Error("corrupt weights file must be ignored")
	}
}

func TestLoadWeightsAppliesValidFile(t *testing.T) {
	a := newTestApp(t)
	os.MkdirAll(a.Cfg.DataDir+"/state", 0o755)
	w := fsrs.DefaultWeights()
	w[0] = 0.42
	b, _ := json.Marshal(weightsFile{Weights: w[:], Scored: 500})
	os.WriteFile(a.Cfg.DataDir+"/state/fsrs-weights.json", b, 0o644)

	a.loadWeights()
	if !a.Sched.HasCustomWeights() {
		t.Fatal("valid weights file should load")
	}
	item := a.Sched.NewItem(engine.TypeRecall, "math", "x", "", 10, time.Now())
	a.Sched.Review(item, engine.GradeGood, time.Now())
	a.Sched.Review(item, engine.GradeGood, item.Due)
	got, ok := a.Sched.CustomWeights()
	if !ok || math.Abs(got[0]-0.42) > 1e-9 {
		t.Errorf("w[0]=%.3f ok=%v, want custom 0.420", got[0], ok)
	}
}

func TestPerDomainWeightsLoadedAndApplied(t *testing.T) {
	a := newTestApp(t)
	os.MkdirAll(filepath.Join(a.Cfg.DataDir, "state"), 0o755)
	globalW := fsrs.DefaultWeights()
	globalW[0] = 0.5
	dsaW := fsrs.DefaultWeights()
	dsaW[0] = 0.7
	gb, _ := json.Marshal(weightsFile{Weights: globalW[:], Scored: 500})
	db, _ := json.Marshal(weightsFile{Weights: dsaW[:], Scored: 300})
	os.WriteFile(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights.json"), gb, 0o644)
	os.WriteFile(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights-dsa.json"), db, 0o644)

	a.loadWeights()
	if !a.Sched.HasCustomWeights() {
		t.Fatal("global weights not loaded")
	}
	got, ok := a.Sched.DomainWeights("dsa")
	if !ok || math.Abs(got[0]-0.7) > 1e-9 {
		t.Errorf("dsa weights = %v ok=%v, want w[0]=0.700", got, ok)
	}
	if fallback, ok := a.Sched.DomainWeights("math"); ok {
		t.Errorf("math should fall back to global fit, got override %v", fallback)
	}
}

func seedDomainHistory(t *testing.T, log *store.Log, domain string, nItems, stepsPer int) {
	t.Helper()
	base := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	params := fsrs.DefaultParam()
	for item := 0; item < nItems; item++ {
		card := fsrs.NewCard()
		at := base.Add(time.Duration(item) * time.Hour)
		for step := 0; step < stepsPer; step++ {
			grade := 3
			if (item+step)%4 == 0 {
				grade = 1
			}
			log.Append(store.ReviewEntry{
				At: at, ItemID: domain + "-" + strconv.Itoa(item), ItemType: engine.TypeRecall,
				Domain: domain, Grade: grade, Stability: card.Stability,
			})
			info := params.Repeat(card, at)
			card = info[fsrs.Rating(grade)].Card
			at = at.Add(time.Duration(8+(item*7+step*13+3)%25) * 24 * time.Hour)
		}
	}
}

func TestOptimizeDomainScopeFitsSeparately(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	seedDomainHistory(t, log, "dsa", 60, 4) // 240 scored points
	seedDomainHistory(t, log, "math", 3, 4) // noise from another domain

	var buf bytes.Buffer
	if err := a.Optimize(&buf, "dsa"); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "domain dsa only") {
		t.Errorf("scope not reported:\n%s", out)
	}
	if strings.Contains(out, "saved") {
		if _, err := os.Stat(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights-dsa.json")); err != nil {
			t.Errorf("per-domain fit not persisted: %v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(a.Cfg.DataDir, "state", "fsrs-weights.json")); err == nil {
			t.Errorf("domain-scoped run must not overwrite the global fit")
		}
	}
}
