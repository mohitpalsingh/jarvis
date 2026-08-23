package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"

	"github.com/mohitpalsingh/jarvis/internal/optimize"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func writeDataFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func validRecallMD(id string) string {
	return "---\nid: " + id + "\ntype: recall\ndomain: math\ntitle: \"Attention derivation\"\nest_minutes: 15\ncreated: 2026-08-01T09:00:00Z\n---\n\nderive it\n"
}

func TestDoctorDeepCleanDir(t *testing.T) {
	a := newTestApp(t)
	writeDataFile(t, filepath.Join(a.Cfg.DataDir, "items", "math", "a-attention.md"), validRecallMD("att1"))

	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	out := buf.String()
	for _, want := range []string{"items: 1 audited, all clean", "references:", "weights: defaults in use"} {
		if !strings.Contains(out, want) {
			t.Errorf("deep doctor missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "✗") {
		t.Errorf("clean dir should have no failures:\n%s", out)
	}
}

func TestDoctorDeepReportsAndQuarantinesBrokenItem(t *testing.T) {
	a := newTestApp(t)
	brokenPath := filepath.Join(a.Cfg.DataDir, "items", "math", "broken.md")
	writeDataFile(t, brokenPath, "not frontmatter at all")

	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	if !strings.Contains(buf.String(), "missing frontmatter") || !strings.Contains(buf.String(), "--fix") {
		t.Fatalf("report-only pass should flag and advise:\n%s", buf.String())
	}

	buf.Reset()
	a.DoctorDeep(&buf, true)
	if !strings.Contains(buf.String(), "quarantined") {
		t.Fatalf("fix pass should quarantine:\n%s", buf.String())
	}
	if _, err := os.Stat(brokenPath); !os.IsNotExist(err) {
		t.Errorf("broken file still in place after fix")
	}
	entries, _ := os.ReadDir(filepath.Join(a.Cfg.DataDir, "quarantine"))
	var moved, reason bool
	for _, e := range entries {
		switch {
		case strings.HasSuffix(e.Name(), ".reason.txt"):
			reason = true
		case strings.HasSuffix(e.Name(), "broken.md"):
			moved = true
		}
	}
	if !moved || !reason {
		t.Errorf("quarantine dir missing file(%v) or reason note(%v)", moved, reason)
	}

	buf.Reset()
	a.DoctorDeep(&buf, false)
	if strings.Contains(buf.String(), "problem file") {
		t.Errorf("post-fix pass still reports problems:\n%s", buf.String())
	}
}

func TestDoctorDeepSchemaIssues(t *testing.T) {
	a := newTestApp(t)
	slaNoDue := "---\nid: sla1\ntype: sla\ndomain: hunt\ntitle: \"Follow up\"\ncreated: 2026-08-01T09:00:00Z\n---\n"
	wrongDomain := "---\nid: dom1\ntype: recall\ndomain: dsa\ntitle: \"Wrong home\"\nest_minutes: 10\ncreated: 2026-08-01T09:00:00Z\n---\n"
	writeDataFile(t, filepath.Join(a.Cfg.DataDir, "items", "hunt", "sla-nodue.md"), slaNoDue)
	writeDataFile(t, filepath.Join(a.Cfg.DataDir, "items", "math", "dom-wrong.md"), wrongDomain)

	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	out := buf.String()
	if !strings.Contains(out, "sla item missing sla_due") {
		t.Errorf("missing sla_due not flagged:\n%s", out)
	}
	if !strings.Contains(out, `domain "dsa" does not match directory "math"`) {
		t.Errorf("domain mismatch not flagged:\n%s", out)
	}
}

func TestDoctorDeepLogParseRateAndRepair(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	base := time.Date(2026, 8, 10, 9, 0, 0, 0, time.Local)
	for i := 0; i < 3; i++ {
		if err := log.Append(store.ReviewEntry{
			At: base.Add(time.Duration(i) * time.Hour), ItemID: "x1",
			ItemType: "recall", Domain: "math", Title: "t", Grade: 3,
			Due: base.Add(24 * time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.OpenFile(log.Path(), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("{this is not json}\n")
	f.Close()

	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	if !strings.Contains(buf.String(), "3/4 records parse (75.0%)") {
		t.Fatalf("parse rate wrong:\n%s", buf.String())
	}

	buf.Reset()
	a.DoctorDeep(&buf, true)
	if !strings.Contains(buf.String(), "repaired review-log.jsonl: dropped 1 line(s)") {
		t.Fatalf("repair not reported:\n%s", buf.String())
	}
	stats := log.ParseStats()
	if stats.Total != 3 || len(stats.BadLines) != 0 {
		t.Errorf("log after repair = %+v, want 3 clean records", stats)
	}
	if !logHasBackup(t, a.Cfg.DataDir, "review-log.jsonl.broken-") {
		t.Errorf("no backup of corrupt log kept in quarantine/")
	}
}

func logHasBackup(t *testing.T, dataDir, prefix string) bool {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(dataDir, "quarantine"))
	for _, b := range entries {
		if strings.HasPrefix(b.Name(), prefix) {
			return true
		}
	}
	return false
}

func TestDoctorDeepDanglingReferences(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	base := time.Date(2026, 8, 10, 9, 0, 0, 0, time.Local)
	if err := log.Append(store.ReviewEntry{
		At: base, ItemID: "ghost-item", ItemType: "recall",
		Domain: "math", Title: "deleted thing", Grade: 3, Due: base,
	}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	if !strings.Contains(buf.String(), "point at unknown items") || !strings.Contains(buf.String(), "ghost-item") {
		t.Errorf("dangling reference not reported:\n%s", buf.String())
	}
}

// The weights verdict must match an independent recomputation of the losses.
func TestDoctorDeepWeightsSanityVerdictMatchesReality(t *testing.T) {
	a := newTestApp(t)
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	base := time.Date(2025, 1, 1, 9, 0, 0, 0, time.Local)

	var hist []optimize.ItemReviews
	for n := 0; n < 6; n++ {
		id := fmt.Sprintf("item-%d", n)
		steps := []optimize.ReviewStep{}
		for i := 0; i < 25; i++ {
			at := base.Add(time.Duration(n*600+i) * time.Hour)
			steps = append(steps, optimize.ReviewStep{At: at, Grade: 1})
			if err := log.Append(store.ReviewEntry{
				At: at, ItemID: id, ItemType: "recall",
				Domain: "math", Title: "t", Grade: 1, Due: at,
			}); err != nil {
				t.Fatal(err)
			}
		}
		hist = append(hist, optimize.ItemReviews{ID: id, Steps: steps})
	}

	// Deliberately distorted fitted weights persisted to disk.
	w := fsrs.DefaultWeights()
	w[0], w[1], w[2] = 20, 20, 20
	writeWeightsFile(t, a.Cfg.DataDir, w[:])

	savedLoss, n := optimize.Loss(hist, w, 0.9)
	defLoss, _ := optimize.Loss(hist, fsrs.DefaultWeights(), 0.9)
	if n < optimize.MinPoints {
		t.Fatalf("fixture too small: %d points", n)
	}

	var buf bytes.Buffer
	a.DoctorDeep(&buf, false)
	out := buf.String()
	if savedLoss > defLoss {
		if !strings.Contains(out, "WORSE than defaults") {
			t.Errorf("expected WORSE verdict (saved %.4f > def %.4f):\n%s", savedLoss, defLoss, out)
		}
	} else if !strings.Contains(out, "beat defaults") {
		t.Errorf("expected healthy verdict (saved %.4f <= def %.4f):\n%s", savedLoss, defLoss, out)
	}
}

func writeWeightsFile(t *testing.T, dataDir string, w []float64) {
	t.Helper()
	dir := filepath.Join(dataDir, "state")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(weightsFile{
		Weights: w, Scored: 150, Initial: 0.5, Final: 0.4,
		Trained: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fsrs-weights.json"), payload, 0o644); err != nil {
		t.Fatal(err)
	}
}
