package app

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func TestPrioritizeBoostsEventDomains(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()

	mathItem := a.Sched.NewItem(engine.TypeRecall, "math", "math card", "", 10, now)
	a.Sched.Review(mathItem, engine.GradeGood, now.Add(-24*time.Hour))
	dsaItem := a.Sched.NewItem(engine.TypeRedo, "dsa", "dsa drill", "", 20, now.Add(-48*time.Hour))
	a.Sched.Review(dsaItem, engine.GradeGood, now.Add(-24*time.Hour))
	a.Store.Save(mathItem)
	a.Store.Save(dsaItem)

	a.PrepEvents.Append(store.PrepEvent{
		ID: "evt00010", Name: "onsite", Date: now.AddDate(0, 0, 3), Domains: []string{"dsa"},
	})

	snap := a.snapshot()
	if len(snap.Queue) < 2 {
		t.Fatalf("queue = %d", len(snap.Queue))
	}
	if snap.Queue[0].Item.Domain != "dsa" {
		t.Errorf("boosted domain must surface first: %v", domains(snap.Queue))
	}
}

func TestPrioritizeInterleavesWhenNoEvents(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()
	var items []*engine.Item
	for i := 0; i < 3; i++ {
		it := a.Sched.NewItem(engine.TypeRecall, "math", "m", "", 5, now)
		a.Sched.Review(it, engine.GradeGood, now)
		items = append(items, it)
		it2 := a.Sched.NewItem(engine.TypeRecall, "dsa", "d", "", 5, now)
		a.Sched.Review(it2, engine.GradeGood, now)
		items = append(items, it2)
	}
	for _, it := range items {
		a.Store.Save(it)
	}

	snap := a.snapshot()
	maxRun, run, cur := 0, "", 0
	for _, q := range snap.Queue {
		if q.Item.Domain == run {
			cur++
			if cur > maxRun {
				maxRun = cur
			}
		} else {
			run = q.Item.Domain
			cur = 0
		}
	}
	if maxRun > 1 {
		t.Errorf("blocking run of %d — interleave not applied: %v", maxRun+1, domains(snap.Queue))
	}
}

func TestWorkloadForecastBucketsAndFlags(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()

	heavyDay := now.AddDate(0, 0, 3)
	for i := 0; i < 5; i++ {
		it := a.Sched.NewItem(engine.TypeRedo, "dsa", "drill", "", 40, now)
		a.Sched.Review(it, engine.GradeGood, now)
		it.Due = heavyDay
		a.Store.Save(it)
	}

	loads := a.WorkloadForecast(14)
	var day *DayLoad
	for i := range loads {
		if loads[i].Date == heavyDay.Format("2006-01-02") {
			day = &loads[i]
		}
	}
	if day == nil {
		t.Fatal("forecast missing the due day")
	}
	if day.Minutes != 200 || day.Items != 5 {
		t.Errorf("day load = %+v, want 200m across 5 items", day)
	}

	var buf strings.Builder
	a.RenderWorkload(&buf)
	if !strings.Contains(buf.String(), "WORKLOAD") || !strings.Contains(buf.String(), "200m") {
		t.Errorf("workload warning missing:\n%s", buf.String())
	}
}

func TestDayViewShowsQueueAndPipeline(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()
	it := a.Sched.NewItem(engine.TypeRedo, "dsa", "day view drill", "", 20, now)
	a.Store.Save(it)
	a.Pipeline.Apply("interview_invite", "Databricks", "SWE", now)

	var buf bytes.Buffer
	a.Day(&buf)
	out := buf.String()
	if !strings.Contains(out, "QUEUE") || !strings.Contains(out, "day view drill") {
		t.Errorf("queue section missing:\n%s", out)
	}
	if !strings.Contains(out, "Databricks") {
		t.Errorf("pipeline section missing:\n%s", out)
	}
}

func domains(qs []engine.QueueEntry) []string {
	out := []string{}
	for _, q := range qs {
		out = append(out, q.Item.Domain)
	}
	return out
}
