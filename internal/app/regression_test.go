package app

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func TestGradeByIDPrefix(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`recall math "softmax gradient" 10m`, &buf)
	item := a.Store.FindByTitle("softmax")[0]

	buf.Reset()
	if err := a.Grade(item.ID[:8], "good", &buf); err != nil {
		t.Fatalf("grade by id prefix failed: %v", err)
	}
	if !strings.Contains(buf.String(), "graded pass") {
		t.Errorf("output: %s", buf.String())
	}
}

func TestDoneByID(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`sla hunt due tomorrow "call Riya" 15m`, &buf)
	item := a.Store.FindByTitle("call Riya")[0]

	buf.Reset()
	if err := a.Done(item.ID[:6], &buf); err != nil {
		t.Fatalf("done by id prefix failed: %v", err)
	}
	if !strings.Contains(buf.String(), "✔ done") {
		t.Errorf("output: %s", buf.String())
	}
}

func TestDateParserDeterministic(t *testing.T) {
	a := newTestApp(t)
	base := a.Now()

	want := time.Date(base.Year(), time.September, 15, 23, 59, 0, 0, base.Location())
	for i := 0; i < 60; i++ {
		got, ok := parseDueWord("sept15", base)
		if !ok || !got.Equal(want) {
			t.Fatalf("sept15 parse %d: %v ok=%v", i, got, ok)
		}
	}
	got, _ := parseDueWord("sep9", base)
	if !got.Equal(time.Date(base.Year(), time.September, 9, 23, 59, 0, 0, base.Location())) {
		t.Errorf("single-digit day sep9: %v", got)
	}
	if _, ok := parseDueWord("someday", base); ok {
		t.Error("unparseable word must return false")
	}
	if _, ok := parseDueWord("jun3", base); !ok {
		t.Error("jun3 should parse")
	}
}

func TestAddUnknownDateErrorsInsteadOfToday(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	err := a.Add(`milestone research "vague plan" by someday`, &buf)
	if err == nil || !strings.Contains(err.Error(), "could not parse date") {
		t.Fatalf("expected date parse error, got %v", err)
	}
	items := a.Store.FindByTitle("vague plan")
	if len(items) != 0 {
		t.Error("item must not be created on bad date")
	}
}

func TestAddQuotedTitleProtectedFromKeywords(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	err := a.Add(`redo dsa "study due diligence notes" 20m`, &buf)
	if err != nil {
		t.Fatalf("quoted title with keyword 'due' must not break: %v", err)
	}
	item := a.Store.FindByTitle("due diligence")[0]
	if item.Title != "study due diligence notes" {
		t.Errorf("title mangled: %q", item.Title)
	}
	if item.SLADue != nil {
		t.Error("redo must not get sla_due")
	}
}

func TestAddUnquotedDueStillWorks(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Add(`sla hunt due fri call Riya re offer 15m`, &buf); err != nil {
		t.Fatal(err)
	}
	item := a.Store.FindByTitle("call Riya")[0]
	if item.SLADue == nil {
		t.Fatal("sla due missing")
	}
	dueDay := item.SLADue.Weekday()
	if dueDay != time.Friday {
		t.Errorf("due weekday = %v, want Friday", dueDay)
	}
}

func TestCadenceSameDayIdempotent(t *testing.T) {
	s := engine.NewScheduler(nil)
	morning := time.Date(2026, 8, 22, 7, 0, 0, 0, time.Local)
	item := s.NewItem(engine.TypeCadence, "research", "floor", "", 60, morning)
	item.PeriodDays = 1

	s.Complete(item, morning)
	s.Complete(item, morning.Add(45*time.Minute))
	if item.Streak != 1 {
		t.Errorf("same-day completion must be idempotent: streak=%d", item.Streak)
	}
	nextDay := time.Date(2026, 8, 23, 0, 45, 0, 0, time.Local)
	s.Complete(item, nextDay)
	if item.Streak != 2 {
		t.Errorf("next calendar day: streak=%d, want 2", item.Streak)
	}
}

func TestIDCollisionResistance(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	for i := 0; i < 30; i++ {
		a.Add(`recall math "card number for collision test"`, &buf)
	}
	if len(a.Store.All()) != 30 {
		t.Errorf("items lost to id collisions: %d/30", len(a.Store.All()))
	}
}
