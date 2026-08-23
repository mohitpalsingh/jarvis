package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func TestTuneReportAndApply(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	base := time.Now()
	for i := 0; i < 30; i++ {
		g := 3
		if i%2 == 0 {
			g = 1
		}
		log.Append(store.ReviewEntry{
			At: base.Add(time.Duration(i) * time.Hour), ItemID: "x",
			ItemType: engine.TypeRecall, Domain: "math", Grade: g,
		})
	}

	var buf bytes.Buffer
	if err := a.Tune(false, &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "RETENTION TUNING") || !strings.Contains(out, "50%") {
		t.Errorf("report wrong:\n%s", out)
	}
	if !strings.Contains(out, "tune apply") {
		t.Errorf("apply hint missing:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(a.Cfg.DataDir, "state", "tuning.json")); !os.IsNotExist(err) {
		t.Error("tuning.json must not exist before apply")
	}

	buf.Reset()
	if err := a.Tune(true, &buf); err != nil {
		t.Fatal(err)
	}
	raw, errr := os.ReadFile(filepath.Join(a.Cfg.DataDir, "state", "tuning.json"))
	if errr != nil {
		t.Fatalf("apply did not persist tuning: %v", errr)
	}
	if !strings.Contains(string(raw), `"math"`) {
		t.Errorf("no math override persisted: %s", raw)
	}
	if !strings.Contains(buf.String(), "applied: math") {
		t.Errorf("apply output missing:\n%s", buf.String())
	}
}

func TestTuningOverridesTakeEffectOnNewApp(t *testing.T) {
	a := newTestApp(t)
	os.MkdirAll(a.Cfg.DataDir+"/state", 0o755)
	os.WriteFile(a.Cfg.DataDir+"/state/tuning.json", []byte(`{"math": 0.95}`), 0o644)

	a.FileLock.Release()
	fresh, err := New(a.Cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := fresh.Sched.RetentionFor("math"); got < 0.949 || got > 0.951 {
		t.Errorf("retention = %v, want ~0.95 from tuning override", got)
	}
}
