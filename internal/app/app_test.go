package app

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/config"
	"github.com/mohitpalsingh/jarvis/internal/store"
	"github.com/mohitpalsingh/jarvis/internal/sync"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	cfg := &config.Config{
		DataDir:      t.TempDir(),
		DailyMinutes: 90,
		Retention: map[string]float64{
			"math": 0.9, "dsa": 0.85, "hunt": 0.85, "work": 0.85, "research": 0.85,
		},
	}
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 8, 22, 21, 0, 0, 0, time.Local)
	a.Now = func() time.Time { return base }
	return a
}

func TestAddRedoAndBriefingShowsIt(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Add(`redo dsa "LC 208 Implement Trie" 25m`, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "added redo [dsa/") {
		t.Errorf("add output: %s", buf.String())
	}

	buf.Reset()
	a.Briefing(&buf)
	out := buf.String()
	if !strings.Contains(out, "LC 208 Implement Trie") {
		t.Errorf("briefing missing new item:\n%s", out)
	}
	if !strings.Contains(out, "25m") {
		t.Errorf("briefing missing est:\n%s", out)
	}
}

func TestAddSLADueTomorrow(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Add(`sla hunt due tomorrow "call Riya re MTS offer" 15m`, &buf); err != nil {
		t.Fatal(err)
	}
	matches := a.Store.FindByTitle("call Riya")
	if len(matches) == 0 || matches[0].SLADue == nil {
		t.Fatal("sla item not created with due date")
	}
	want := time.Date(2026, 8, 23, 12, 0, 0, 0, time.Local)
	if !matches[0].SLADue.Equal(want) {
		t.Errorf("due = %v, want tomorrow noon-ish %v", matches[0].SLADue, want)
	}
}

func TestAddMilestoneByDate(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Add(`milestone research by oct31 "blog post part 1" 120m`, &buf); err != nil {
		t.Fatal(err)
	}
	item := a.Store.FindByTitle("blog post")[0]
	want := time.Date(2026, 10, 31, 23, 59, 0, 0, time.Local)
	if item.TargetDate == nil || !item.TargetDate.Equal(want) {
		t.Fatalf("target = %v, want %v", item.TargetDate, want)
	}
}

func TestDoneCadenceStreak(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`cadence research "Sunday floor deep work" 60m`, &buf)
	buf.Reset()
	if err := a.Done("Sunday floor", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "streak 1") {
		t.Errorf("done output: %s", buf.String())
	}
	item := a.Store.FindByTitle("Sunday floor")[0]
	if item.Streak != 1 || item.LastDone == nil {
		t.Errorf("streak state wrong: %+v", item)
	}
}

func TestGradeFlowPersistsState(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`recall math "scaled dot-product attention derivation" 10m`, &buf)
	buf.Reset()
	if err := a.Grade("scaled dot-product", "good", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "graded pass") {
		t.Errorf("grade output: %s", buf.String())
	}
	item := a.Store.FindByTitle("scaled dot-product")[0]
	if item.Reps != 1 {
		t.Errorf("reps = %d, want 1", item.Reps)
	}
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err != nil || len(entries) != 1 {
		t.Fatalf("review log entries = %d, err=%v", len(entries), err)
	}
	if entries[0].Domain != "math" || entries[0].Grade != 3 {
		t.Errorf("log entry wrong: %+v", entries[0])
	}
}

func TestSyncWithMockMailUpdatesPipeline(t *testing.T) {
	a := newTestApp(t)
	a.Mail = sync.NewMockMailClient()
	var buf bytes.Buffer
	if err := a.Sync(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Human reply — Salesforce") && !strings.Contains(out, "+ Human reply") {
		t.Errorf("sync should surface salesforce human reply:\n%s", out)
	}
	if !strings.Contains(out, "silent") {
		t.Errorf("funnel line missing:\n%s", out)
	}

	buf.Reset()
	a.Hunt(&buf)
	if !strings.Contains(buf.String(), "Databricks") {
		t.Errorf("hunt view missing databricks:\n%s", buf.String())
	}
}

func TestNoteFindRememberEndToEnd(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer

	if err := a.Note("FSRS beats SM-2 for irregular review #idea #scheduler", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "captured") {
		t.Errorf("note output: %s", buf.String())
	}

	buf.Reset()
	if err := a.Inbox(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "FSRS beats SM-2") {
		t.Errorf("inbox listing:\n%s", buf.String())
	}

	buf.Reset()
	if err := a.Find("fsrs", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(buf.String()), "fsrs") {
		t.Errorf("find failed:\n%s", buf.String())
	}

	buf.Reset()
	if err := a.Remember("scheduler", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "NOTES") {
		t.Errorf("remember grouping broken:\n%s", buf.String())
	}
}

func TestPromoteFromInboxToCard(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Note("derive backprop through attention #math", &buf)
	entries, _ := a.Brain.ReadInbox()
	if len(entries) != 1 {
		t.Fatal("inbox should have one entry")
	}
	buf.Reset()
	if err := a.Promote("0 math", &buf); err != nil {
		t.Fatalf("promote line 0: %v", err)
	}
	left, _ := a.Brain.ReadInbox()
	if len(left) != 0 {
		t.Error("inbox not emptied after promote")
	}
	items := a.Store.FindByTitle("backprop")
	if len(items) == 0 || items[0].Domain != "math" {
		t.Error("promoted card missing from store")
	}
}

func TestReviewInteractiveSession(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`redo dsa "LC 421 Maximum XOR" 25m`, &buf)
	item := a.Store.FindByTitle("LC 421")[0]

	input := bufio.NewReader(strings.NewReader("n\n3\ny\n"))
	buf.Reset()
	if err := a.Review(&buf, input); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "review session · 1 items") {
		t.Errorf("session header missing:\n%s", out)
	}
	if !strings.Contains(out, "graded pass") {
		t.Errorf("grading missing:\n%s", out)
	}
	updated, _ := a.Store.Get(item.ID)
	if updated.Reps != 1 {
		t.Errorf("reps = %d, want 1 after session", updated.Reps)
	}
}
