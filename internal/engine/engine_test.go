package engine

import (
	"math"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"
)

func retention() map[string]float64 {
	return map[string]float64{"math": 0.90, "dsa": 0.85}
}

func mkScheduler() *Scheduler { return NewScheduler(retention()) }

func TestNewRecallGoodInterval(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := s.NewItem(TypeRecall, "math", "LA intuition", "vectors", 10, now)

	if item.Reps != 0 || item.Stability != 0 {
		t.Fatalf("new item should be fresh fsrs card, got %+v", item)
	}
	if err := s.Review(item, GradeGood, now); err != nil {
		t.Fatal(err)
	}
	if item.Reps != 1 {
		t.Fatalf("reps = %d, want 1", item.Reps)
	}
	if got := item.Due.Sub(now); got != 10*time.Minute {
		t.Errorf("first Good: due in %v, want 10m (learning step)", got)
	}

	reviewAt := now.Add(10 * time.Minute)
	if err := s.Review(item, GradeGood, reviewAt); err != nil {
		t.Fatal(err)
	}
	wantDays := time.Duration(math.Round(4.1386)) * 24 * time.Hour
	got := item.Due.Sub(reviewAt)
	if got != wantDays {
		t.Errorf("graduated Good: due in %v, want %v", got, wantDays)
	}
}

func TestLapseResetsToRelearning(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := s.NewItem(TypeRedo, "dsa", "LC 208", "", 25, now)
	s.Review(item, GradeGood, now)
	s.Review(item, GradeGood, now.Add(10*time.Minute))
	if fsrs.State(item.State) != fsrs.Review {
		t.Fatalf("state = %v, want Review before lapse test", item.State)
	}
	s.Review(item, GradeAgain, now.Add(48*time.Hour))

	if item.Lapses != 1 {
		t.Errorf("Lapses = %d, want 1", item.Lapses)
	}
	if fsrs.State(item.State) != fsrs.Relearning {
		t.Errorf("State = %v, want Relearning", item.State)
	}
}

func TestReviewNonSRSRejected(t *testing.T) {
	s := mkScheduler()
	now := time.Now()
	sla := s.NewItem(TypeSLA, "hunt", "follow up", "", 5, now)
	if err := s.Review(sla, GradeGood, now); err == nil {
		t.Error("reviewing an sla should error")
	}
}

func TestRetrievabilityDecays(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := s.NewItem(TypeRecall, "math", "x", "", 10, now)
	s.Review(item, GradeGood, now)

	r0, ok := s.Retrievability(item, now)
	if !ok || r0 < 0.99 {
		t.Errorf("R at review time = %v, want ~1", r0)
	}
	later := now.Add(5 * 24 * time.Hour)
	r5, _ := s.Retrievability(item, later)
	if r5 >= r0 || r5 < 0.8 {
		t.Errorf("R after 5d = %v, want decaying but high", r5)
	}
}

func TestDecayForecastHitsThresholdAtStability(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := s.NewItem(TypeRecall, "math", "x", "", 10, now)
	s.Review(item, GradeGood, now)

	fc, ok := s.DecayForecast(item, 0.9, now)
	if !ok {
		t.Fatal("forecast should work for reviewed item")
	}
	want := now.Add(time.Duration(math.Round(4.1386)) * 24 * time.Hour)
	if diff := fc.Sub(want); diff > 24*time.Hour || diff < -24*time.Hour {
		t.Errorf("forecast for R=0.9 = %v, want ~%v", fc, want)
	}
}

func TestCompleteSLA(t *testing.T) {
	s := mkScheduler()
	now := time.Now()
	item := s.NewItem(TypeSLA, "hunt", "call recruiter", "", 5, now)
	due := now.Add(48 * time.Hour)
	item.SLADue = &due

	if item.Overdue(now) {
		t.Error("not overdue before due")
	}
	if err := s.Complete(item, now); err != nil {
		t.Fatal(err)
	}
	if !item.IsDone() {
		t.Error("sla should be done after Complete")
	}
}

func TestCadenceStreak(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 1, 10, 0, 0, 0, time.Local)
	item := s.NewItem(TypeCadence, "research", "weekly floor", "", 60, now)
	item.PeriodDays = 7

	if err := s.Complete(item, now); err != nil {
		t.Fatal(err)
	}
	if item.Streak != 1 {
		t.Fatalf("streak = %d, want 1", item.Streak)
	}
	s.Complete(item, now.Add(6*24*time.Hour))
	if item.Streak != 2 {
		t.Errorf("streak after 6d = %d, want 2", item.Streak)
	}
	s.Complete(item, now.Add(30*24*time.Hour))
	if item.Streak != 1 {
		t.Errorf("streak after 24d gap = %d, want reset to 1", item.Streak)
	}
}

func TestMilestoneCountdown(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := s.NewItem(TypeMilestone, "research", "blog post", "", 120, now)
	target := time.Date(2026, 10, 31, 0, 0, 0, 0, time.Local)
	item.TargetDate = &target

	snap := s.BuildSnapshot([]*Item{item}, now, 90)
	if len(snap.Milestones) != 1 {
		t.Fatal("milestone missing from snapshot")
	}
	if snap.Milestones[0].DaysLeft != 69 {
		t.Errorf("DaysLeft = %d, want 69", snap.Milestones[0].DaysLeft)
	}
	if snap.Milestones[0].Overdue {
		t.Error("future milestone marked overdue")
	}
}

func TestQueueBudgetAndPriority(t *testing.T) {
	s := mkScheduler()
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)

	overdue := s.NewItem(TypeRedo, "dsa", "overdue redo", "", 25, now)
	s.Review(overdue, GradeGood, now.Add(-72*time.Hour))

	fresh := s.NewItem(TypeRecall, "math", "fresh card", "", 10, now)

	dueSoon := s.NewItem(TypeRecall, "dsa", "due soon", "", 40, now)
	s.Review(dueSoon, GradeGood, now.Add(-24*time.Hour))

	sla := s.NewItem(TypeSLA, "hunt", "overdue sla", "", 5, now)
	past := now.Add(-30 * time.Hour)
	sla.SLADue = &past

	snap := s.BuildSnapshot([]*Item{overdue, fresh, dueSoon, sla}, now, 90)

	if len(snap.SLAs) != 1 || !snap.SLAs[0].Overdue || snap.SLAs[0].Tier() != 3 {
		t.Fatalf("sla status wrong: %+v", snap.SLAs)
	}
	if snap.UsedMinutes != 75 {
		t.Errorf("UsedMinutes = %d, want 75", snap.UsedMinutes)
	}
	if len(snap.Queue) != 3 || len(snap.Slipped) != 0 {
		t.Fatalf("queue = %d slipped = %d, want 3/0", len(snap.Queue), len(snap.Slipped))
	}
	if snap.Queue[0].Item.ID != overdue.ID {
		t.Errorf("most overdue item should be first, got %s", snap.Queue[0].Item.Title)
	}
}

func TestQueueSlipsWhenOverBudget(t *testing.T) {
	s := mkScheduler()
	now := time.Now()
	var items []*Item
	for i := 0; i < 4; i++ {
		it := s.NewItem(TypeRecall, "math", "card", "", 40, now)
		s.Review(it, GradeGood, now.Add(-48*time.Hour))
		items = append(items, it)
	}
	snap := s.BuildSnapshot(items, now, 90)
	if len(snap.Queue) != 2 || len(snap.Slipped) != 2 {
		t.Errorf("queue=%d slipped=%d, want 2/2", len(snap.Queue), len(snap.Slipped))
	}
	if snap.UsedMinutes != 80 {
		t.Errorf("UsedMinutes = %d, want 80", snap.UsedMinutes)
	}
}

func TestParseItemType(t *testing.T) {
	for _, want := range AllTypes {
		got, err := ParseItemType(string(want))
		if err != nil || got != want {
			t.Errorf("ParseItemType(%q) = %v, %v", want, got, err)
		}
	}
	if _, err := ParseItemType("bogus"); err == nil {
		t.Error("bogus type should error")
	}
}
