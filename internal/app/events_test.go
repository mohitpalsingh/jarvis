package app

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func TestEventAddListRoundtrip(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer

	if err := a.EventAdd("salesforce loop on fri domains hunt", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "event 'salesforce loop'") {
		t.Errorf("add output: %s", buf.String())
	}

	ev, err := a.PrepEvents.FindByName("salesforce")
	if err != nil || ev == nil {
		t.Fatalf("find by partial name: %v %v", ev, err)
	}
	if !containsFold(ev.Domains, "hunt") {
		t.Errorf("domains = %v", ev.Domains)
	}
	wantDay := time.Date(2026, 8, 28, 18, 0, 0, 0, time.Local)
	if !ev.Date.Equal(wantDay) {
		t.Errorf("date = %v, want Friday Aug 28 18:00", ev.Date)
	}

	buf.Reset()
	if err := a.EventList(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "salesforce loop") || !strings.Contains(buf.String(), "(6d)") {
		t.Errorf("list output:\n%s", buf.String())
	}
}

func TestEventDoneCloses(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.EventAdd("google loop on mon", &buf)
	buf.Reset()
	if err := a.EventDone("google", &buf); err != nil {
		t.Fatal(err)
	}
	ev, _ := a.PrepEvents.FindByName("google")
	if ev != nil {
		t.Error("closed event should not be findable as upcoming")
	}
	buf.Reset()
	a.EventAdd("google retry on tue", &buf)
	buf.Reset()
	if err := a.EventDone("nonexistent-xyz", &buf); err == nil {
		t.Error("closing unknown event must error")
	}
}

func TestForecastFlagsDecayedItems(t *testing.T) {
	a := newTestApp(t)

	reviewed := time.Date(2026, 7, 1, 9, 0, 0, 0, time.Local)
	item := a.Sched.NewItem(engine.TypeRedo, "dsa", "trie drill", "", 20, reviewed)
	a.Sched.Review(item, engine.GradeGood, reviewed)
	a.Store.Save(item)

	eventDate := a.Now().AddDate(0, 0, 5)
	ev := store.PrepEvent{ID: "evt00001", Name: "interview", Date: eventDate}

	entries := a.ForecastFor(ev)
	if len(entries) != 1 {
		t.Fatalf("forecast entries = %d, want 1 (stability ~4d, event in 5d+36d since review)", len(entries))
	}
	if entries[0].Retrievability >= 0.80 {
		t.Errorf("retrievability %.2f should be below threshold", entries[0].Retrievability)
	}
}

func TestForecastSkipsFreshItemsAndDomainFilter(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()

	fresh := a.Sched.NewItem(engine.TypeRecall, "math", "fresh card", "", 10, now)
	a.Sched.Review(fresh, engine.GradeGood, now)
	a.Store.Save(fresh)

	old := a.Sched.NewItem(engine.TypeRedo, "dsa", "old drill", "", 20, now.AddDate(0, 0, -60))
	a.Sched.Review(old, engine.GradeGood, now.AddDate(0, 0, -60))
	a.Store.Save(old)

	ev := store.PrepEvent{ID: "evt00002", Name: "loop", Date: now.AddDate(0, 0, 3), Domains: []string{"math"}}
	entries := a.ForecastFor(ev)
	for _, e := range entries {
		if e.Item.Domain != "math" {
			t.Errorf("domain filter leaked: %s", e.Item.Domain)
		}
	}
	if len(entries) != 0 {
		t.Errorf("freshly-reviewed math card should not be at risk: %+v", entries)
	}
}

func TestCramSessionGradesWorstFirst(t *testing.T) {
	a := newTestApp(t)
	base := time.Date(2026, 6, 1, 9, 0, 0, 0, time.Local)

	worse := a.Sched.NewItem(engine.TypeRedo, "dsa", "worse drill", "", 20, base)
	a.Sched.Review(worse, engine.GradeGood, base)
	better := a.Sched.NewItem(engine.TypeRecall, "dsa", "better recall", "", 10, base.Add(24*time.Hour))
	a.Sched.Review(better, engine.GradeGood, base.Add(24*time.Hour))
	a.Store.Save(worse)
	a.Store.Save(better)

	a.PrepEvents.Append(store.PrepEvent{ID: "evt00003", Name: "amazon loop", Date: a.Now().AddDate(0, 0, 10)})

	input := strings.NewReader("3\ny\n3\ny\n")
	var buf bytes.Buffer
	if err := a.Cram("amazon", &buf, func() (string, bool) { return readFrom(input) }); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	idxWorse := strings.Index(out, "worse drill")
	idxBetter := strings.Index(out, "better recall")
	if idxWorse < 0 || idxBetter < 0 {
		t.Fatalf("cram missing items:\n%s", out)
	}
	if idxWorse > idxBetter {
		t.Errorf("worst retrievability must come first")
	}
	if !strings.Contains(out, "graded pass") {
		t.Errorf("grading missing:\n%s", out)
	}
}

func TestBriefingShowsForecastLine(t *testing.T) {
	a := newTestApp(t)
	base := time.Date(2026, 6, 1, 9, 0, 0, 0, time.Local)
	item := a.Sched.NewItem(engine.TypeRedo, "dsa", "decay candidate", "", 20, base)
	a.Sched.Review(item, engine.GradeGood, base)
	a.Store.Save(item)

	a.PrepEvents.Append(store.PrepEvent{
		ID: "evt00004", Name: "big interview",
		Date: a.Now().AddDate(0, 0, 4), CreatedAt: a.Now(),
	})

	var buf bytes.Buffer
	a.Briefing(&buf)
	out := buf.String()
	if !strings.Contains(out, "FORECAST") || !strings.Contains(out, "big interview") {
		t.Errorf("briefing missing forecast section:\n%s", out)
	}
	if !strings.Contains(out, "cram big") {
		t.Errorf("cram hint missing:\n%s", out)
	}
}

func readFrom(r *strings.Reader) (string, bool) {
	var sb strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			sb.WriteByte(buf[0])
			if buf[0] == '\n' {
				return strings.TrimSpace(sb.String()), true
			}
		}
		if err != nil {
			return "", false
		}
	}
}
