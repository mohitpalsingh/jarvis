package brief

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func buildSnap(t *testing.T) (*engine.Scheduler, *engine.Snapshot, time.Time) {
	t.Helper()
	s := engine.NewScheduler(map[string]float64{"dsa": 0.85, "math": 0.9})
	now := time.Date(2026, 8, 24, 7, 2, 0, 0, time.Local)

	sla := s.NewItem(engine.TypeSLA, "hunt", "Salesforce callback — Riya", "", 15, now)
	due := time.Date(2026, 8, 24, 18, 0, 0, 0, time.Local)
	sla.SLADue = &due

	overdueSLA := s.NewItem(engine.TypeSLA, "hunt", "Metaforms takehome", "", 30, now)
	past := now.Add(-30 * time.Hour)
	overdueSLA.SLADue = &past

	redo := s.NewItem(engine.TypeRedo, "dsa", "LC 421 Maximum XOR", "", 25, now)
	s.Review(redo, engine.GradeGood, now.Add(-72*time.Hour))

	recall := s.NewItem(engine.TypeRecall, "math", "attention mechanics", "", 10, now)
	s.Review(recall, engine.GradeGood, now.Add(10*time.Minute))
	s.Review(recall, engine.GradeGood, now.Add(-48*time.Hour))

	milestone := s.NewItem(engine.TypeMilestone, "research", "blog post draft", "", 120, now)
	target := time.Date(2026, 10, 31, 0, 0, 0, 0, time.Local)
	milestone.TargetDate = &target

	cadence := s.NewItem(engine.TypeCadence, "research", "Sunday floor", "", 60, now)
	cadence.PeriodDays = 7
	doneAt := now.AddDate(0, 0, -10)
	cadence.LastDone = &doneAt
	cadence.Streak = 3

	items := []*engine.Item{sla, overdueSLA, redo, recall, milestone, cadence}
	return s, s.BuildSnapshot(items, now, 90), now
}

func TestDailyBriefingSections(t *testing.T) {
	s, snap, now := buildSnap(t)
	_ = s
	var buf bytes.Buffer
	Daily(&buf, Input{
		Snap:     snap,
		Now:      now,
		Greeting: "☀",
		Streaks:  Streaks{Floor: 3, Referrals: 2, ReferralGoal: 5},
		Funnel: &FunnelStats{
			Applied:    8,
			HumanReply: 2,
			ATSReject:  5,
			Silent14d:  3,
			NewEvents: []store.Event{
				{At: now, Kind: "email", Summary: "Databricks replied — recruiter screen request"},
			},
			SyncedAt: &now,
		},
	})

	out := buf.String()
	for _, want := range []string{
		"Mon Aug 24",
		"floor 3🔥",
		"90 min",
		"ACTIONS DUE",
		"OVERDUE 30h — Metaforms takehome",
		"today — Salesforce callback",
		"DUE",
		"LC 421 Maximum XOR",
		"attention mechanics",
		"PIPELINE",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("briefing missing %q\n---\n%s", want, out)
		}
	}
}

func TestDailyBriefingCadenceAndMilestones(t *testing.T) {
	s, snap, now := buildSnap(t)
	_ = s
	var buf bytes.Buffer
	Daily(&buf, Input{
		Snap:     snap,
		Now:      now,
		Greeting: "☀",
		Streaks:  Streaks{Referrals: 2, ReferralGoal: 5},
	})

	out := buf.String()
	if !strings.Contains(out, "sunday floor BROKEN") {
		t.Errorf("cadence broken not flagged:\n%s", out)
	}
	if !strings.Contains(out, "blog post draft: 67d") {
		t.Errorf("milestone countdown missing:\n%s", out)
	}
	if !strings.Contains(out, "referrals 2/5") {
		t.Errorf("referral streak missing:\n%s", out)
	}
}

func TestDailyQuietDay(t *testing.T) {
	s := engine.NewScheduler(nil)
	now := time.Date(2026, 8, 25, 7, 0, 0, 0, time.Local)
	snap := s.BuildSnapshot(nil, now, 90)

	var buf bytes.Buffer
	Daily(&buf, Input{Snap: snap, Now: now, Greeting: "☀"})
	out := buf.String()
	if strings.Contains(out, "ACTIONS DUE") || strings.Contains(out, "DUE\n") {
		t.Errorf("quiet day should have no due sections:\n%s", out)
	}
	if !strings.Contains(out, "help") {
		t.Error("footer hint missing")
	}
}

func TestWeeklyReport(t *testing.T) {
	_, snap, now := buildSnap(t)
	reviews := []store.ReviewEntry{}
	base := now.AddDate(0, 0, -3)
	for i := 0; i < 5; i++ {
		reviews = append(reviews, store.ReviewEntry{At: base.Add(time.Duration(i) * 12 * time.Hour), Domain: "dsa", Grade: 3})
	}
	reviews = append(reviews, store.ReviewEntry{At: base, Domain: "math", Grade: 1})

	var buf bytes.Buffer
	Weekly(&buf, reviews, now, snap)
	out := buf.String()
	for _, want := range []string{"WEEKLY REPORT", "reviews: 6 total", "17% fail rate", "dsa", "open loops"} {
		if !strings.Contains(out, want) {
			t.Errorf("weekly missing %q\n---\n%s", want, out)
		}
	}
}
