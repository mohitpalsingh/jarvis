package app

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// seedStableDueItem creates an SRS item reviewed `last` with real scheduler
// state, then pins its due date onto a specific day.
func seedStableDueItem(t *testing.T, a *App, title string, last time.Time, due time.Time, est int) *engine.Item {
	t.Helper()
	item := a.Sched.NewItem(engine.TypeRedo, "dsa", title, "", est, last.Add(-24*time.Hour))
	if err := a.Sched.Review(item, engine.GradeGood, last); err != nil {
		t.Fatal(err)
	}
	item.Due = due
	if err := a.Store.Save(item); err != nil {
		t.Fatal(err)
	}
	return item
}

func TestRebalanceShiftsStableItemsOffOverloadedDay(t *testing.T) {
	a := newTestApp(t)
	base := a.Now()
	overloaded := base.AddDate(0, 0, 2) // day after tomorrow
	var items []*engine.Item
	for i := 0; i < 5; i++ {
		it := seedStableDueItem(t, a,
			"LC stable drill "+string(rune('A'+i)),
			base.Add(-time.Duration(i)*time.Hour), overloaded.Add(9*time.Hour), 30)
		items = append(items, it)
	}

	var buf bytes.Buffer
	if err := a.Rebalance(&buf, false); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "PROPOSED") || !strings.Contains(out, "report-only") {
		t.Fatalf("report pass wrong:\n%s", out)
	}

	buf.Reset()
	if err := a.Rebalance(&buf, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "APPLIED") {
		t.Fatalf("apply pass wrong:\n%s", buf.String())
	}
	moved := 0
	for _, it := range items {
		day := it.Due.Format("2006-01-02")
		if day != overloaded.Format("2006-01-02") {
			moved++
			if it.Due.Before(overloaded) {
				t.Errorf("item moved backwards to %v", it.Due)
			}
		}
	}
	if moved == 0 {
		t.Errorf("no items were shifted:\n%s", buf.String())
	}
	// The forecast for the previously-overloaded day must now fit the budget.
	for _, d := range a.WorkloadForecast(14) {
		if d.Date == overloaded.Format("2006-01-02") && d.Minutes > a.Cfg.DailyMinutes {
			t.Errorf("day %s still over budget: %dm", d.Date, d.Minutes)
		}
	}
	// Shifts must be persisted.
	a.FileLock.Release()
	a2, err := New(a.Cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a2.FileLock.Release()
	got, ok := a2.Store.Get(items[0].ID)
	if !ok || got.Due.Equal(overloaded.Add(9*time.Hour)) {
		t.Errorf("shift not persisted to disk (due=%v)", got.Due)
	}
}

func TestRebalanceNeverCrossesForgettingFloor(t *testing.T) {
	a := newTestApp(t)
	base := a.Now()
	target := base.AddDate(0, 0, 1)
	// 12 near-forgotten items (stability decayed below floor): none may move.
	for i := 0; i < 12; i++ {
		item := a.Sched.NewItem(engine.TypeRecall, "dsa", "faded card "+string(rune('a'+i)), "", 10, base.AddDate(0, 0, -30))
		last := base.AddDate(0, 0, -3)
		if err := a.Sched.Review(item, engine.GradeHard, last); err != nil {
			t.Fatal(err)
		}
		item.Stability = 0.8 // force deep-below-floor retrievability
		item.Due = target.Add(9 * time.Hour)
		if err := a.Store.Save(item); err != nil {
			t.Fatal(err)
		}
	}

	var buf bytes.Buffer
	if err := a.Rebalance(&buf, true); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "too close to forgetting to move safely") {
		t.Fatalf("expected immovable-items warning:\n%s", out)
	}
	if strings.Contains(out, "APPLIED") {
		t.Fatalf("floor items must never be shifted:\n%s", out)
	}
	for _, it := range a.Store.All() {
		if !it.Due.Equal(target.Add(9 * time.Hour)) {
			t.Errorf("immovable item was moved to %v", it.Due)
		}
	}
}

func TestRebalanceNoopWhenUnderBudget(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Rebalance(&buf, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "nothing to rebalance") {
		t.Errorf("empty store should be a no-op:\n%s", buf.String())
	}
}
