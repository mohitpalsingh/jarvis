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

	"jarvis/internal/engine"
	"jarvis/internal/store"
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
	if err := a.Optimize(&buf); err != nil {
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
