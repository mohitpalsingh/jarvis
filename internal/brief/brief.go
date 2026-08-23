package brief

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

type FunnelStats struct {
	Applied    int
	HumanReply int
	ATSReject  int
	Silent14d  int
	NewEvents  []store.Event
	SyncedAt   *time.Time
}

type Streaks struct {
	Floor         int
	ReviewDays    int
	CaptureStreak int
	Referrals     int
	ReferralGoal  int
}

type Input struct {
	Snap      *engine.Snapshot
	Now       time.Time
	Streaks   Streaks
	Funnel    *FunnelStats
	Greeting  string
	Forecast  []string
	AlertBell bool
}

func Daily(w io.Writer, in Input) {
	snap := in.Snap
	fmt.Fprintf(w, "%s %s · ", in.Greeting, in.Now.Format("Mon Jan 2"))
	if in.Streaks.Floor > 0 {
		fmt.Fprintf(w, "floor %d🔥 · ", in.Streaks.Floor)
	}
	budget := snap.BudgetMinutes
	if snap.UsedMinutes > budget {
		budget = snap.UsedMinutes
	}
	fmt.Fprintf(w, "%d/%d min committed\n\n", snap.UsedMinutes, budget)

	tier1, tier2, tier3 := false, false, false
	for _, s := range snap.SLAs {
		switch s.Tier() {
		case 3:
			tier3 = true
		case 2:
			tier2 = true
		case 1:
			tier1 = true
		}
	}
	if in.AlertBell && (tier2 || tier3) {
		fmt.Fprint(w, "\a")
	}
	if tier1 || tier2 || tier3 {
		fmt.Fprintln(w, "⚠ ACTIONS DUE")
		for _, s := range snap.SLAs {
			switch s.Tier() {
			case 3:
				fmt.Fprintf(w, " ✗ OVERDUE %.0fh — %s [%s]\n", s.HoursOverdue, s.Item.Title, s.Item.Domain)
			case 2:
				fmt.Fprintf(w, " ✗ overdue %.0fh — %s [%s]\n", s.HoursOverdue, s.Item.Title, s.Item.Domain)
			case 1:
				fmt.Fprintf(w, " • today — %s [%s]\n", s.Item.Title, s.Item.Domain)
			}
		}
		fmt.Fprintln(w)
	}

	var soon []engine.Item
	for _, s := range snap.SLAs {
		if s.Tier() == 0 {
			d := s.Item.DueAt()
			if d.Sub(snap.Now) <= 72*time.Hour {
				soon = append(soon, *s.Item)
			}
		}
	}
	if len(soon) > 0 {
		sortItemsByDue(soon)
		fmt.Fprintln(w, "UPCOMING ACTIONS")
		for _, it := range soon {
			fmt.Fprintf(w, " ◦ %s — %s [%s]\n", it.DueAt().Format("Mon 15:04"), it.Title, it.Domain)
		}
		fmt.Fprintln(w)
	}

	if len(snap.Queue) > 0 || len(snap.Slipped) > 0 {
		fmt.Fprintln(w, "DUE")
		for _, q := range snap.Queue {
			marker := "→"
			note := ""
			switch {
			case q.Reason == "overdue":
				marker = "✗"
			case q.Reason == "new":
				note = " · new"
			}
			fmt.Fprintf(w, " %s %-46s %2dm%s\n", marker, Truncate(q.Item.Title, 46), q.Item.EstMinutes, note)
		}
		for _, q := range snap.Slipped {
			fmt.Fprintf(w, " … slips to tomorrow: %s (%dm)\n", Truncate(q.Item.Title, 40), q.Item.EstMinutes)
		}
		fmt.Fprintln(w)
	}

	if in.Funnel != nil && (len(in.Funnel.NewEvents) > 0 || in.Funnel.Applied > 0) {
		fmt.Fprintln(w, "PIPELINE")
		for _, e := range in.Funnel.NewEvents {
			fmt.Fprintf(w, " + %s [%s]\n", e.Summary, e.Kind)
		}
		if in.Funnel.Silent14d > 0 {
			fmt.Fprintf(w, " %d apps silent ≥14d — nudges queued\n", in.Funnel.Silent14d)
		}
		if in.Funnel.SyncedAt != nil {
			fmt.Fprintf(w, " synced %s · %d applied · %d human replies · %d ats rejects\n",
				in.Funnel.SyncedAt.Format("15:04"), in.Funnel.Applied, in.Funnel.HumanReply, in.Funnel.ATSReject)
		}
		fmt.Fprintln(w)
	}

	if len(in.Forecast) > 0 {
		fmt.Fprintln(w, "FORECAST")
		for _, line := range in.Forecast {
			fmt.Fprintf(w, " ⚡ %s\n", line)
		}
		fmt.Fprintln(w)
	}

	var cadenceParts []string
	for _, c := range snap.Cadences {
		label := strings.ToLower(Truncate(c.Item.Title, 18))
		switch {
		case c.Broken:
			cadenceParts = append(cadenceParts, fmt.Sprintf("%s BROKEN", label))
		case c.DueToday:
			cadenceParts = append(cadenceParts, fmt.Sprintf("%s due today", label))
		default:
			cadenceParts = append(cadenceParts, fmt.Sprintf("%s ok(%d)", label, c.Item.Streak))
		}
	}
	if len(snap.Cadences) > 0 {
		fmt.Fprintf(w, "CADENCE  %s\n", strings.Join(cadenceParts, " · "))
	}

	var streakBits []string
	if in.Streaks.ReviewDays > 0 {
		streakBits = append(streakBits, fmt.Sprintf("reviews %dd", in.Streaks.ReviewDays))
	}
	if in.Streaks.ReferralGoal > 0 {
		streakBits = append(streakBits, fmt.Sprintf("referrals %d/%d", in.Streaks.Referrals, in.Streaks.ReferralGoal))
	}
	if len(streakBits) > 0 {
		fmt.Fprintf(w, "STREAKS  %s\n", strings.Join(streakBits, " · "))
	}

	if len(snap.Milestones) > 0 {
		var bits []string
		for i, m := range snap.Milestones {
			if i >= 3 {
				break
			}
			bits = append(bits, fmt.Sprintf("%s: %dd", Truncate(m.Item.Title, 24), m.DaysLeft))
		}
		fmt.Fprintf(w, "⏳ %s\n", strings.Join(bits, " · "))
	}

	if len(snap.Upcoming) > 0 {
		fmt.Fprintf(w, "\nnext 3 days: ")
		for i, u := range snap.Upcoming {
			if i > 0 {
				fmt.Fprint(w, ", ")
			}
			fmt.Fprintf(w, "%s (%s)", Truncate(u.Title, 30), u.Due.Format("Jan 2"))
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, "\ntype 'next' to start · 'review' to grade · 'help' for commands")
}

func Weekly(w io.Writer, reviews []store.ReviewEntry, now time.Time, snap *engine.Snapshot) {
	start := now.AddDate(0, 0, -6)
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())

	fmt.Fprintf(w, "WEEKLY REPORT · %s → %s\n", start.Format("Jan 2"), now.Format("Jan 2"))

	perDay := map[string]int{}
	perDomain := map[string]int{}
	lapses := 0
	total := 0
	for _, r := range reviews {
		if r.At.Before(start) {
			continue
		}
		total++
		perDay[r.At.Format("Mon")]++
		perDomain[r.Domain]++
		if r.Grade == 1 {
			lapses++
		}
	}
	fmt.Fprintf(w, "\nreviews: %d total · %.0f%% fail rate\n", total, pct(lapses, total))

	var domains []string
	for d := range perDomain {
		domains = append(domains, d)
	}
	sortStrings(domains)
	for _, d := range domains {
		fmt.Fprintf(w, "  %-10s %d\n", d, perDomain[d])
	}

	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	fmt.Fprintln(w, "\nactivity:")
	for _, day := range days {
		n := perDay[day]
		bar := strings.Repeat("█", n)
		if bar == "" {
			bar = "·"
		}
		fmt.Fprintf(w, "  %s %s %d\n", day, bar, n)
	}

	if snap != nil {
		openSLA, openDue := 0, 0
		for _, s := range snap.SLAs {
			if s.Overdue {
				openSLA++
			}
		}
		openDue = len(snap.Queue) + len(snap.Slipped)
		fmt.Fprintf(w, "\nopen loops: %d overdue slas · %d items due/backlogged\n", openSLA, openDue)
	}
	RetentionCurve(w, reviews)
}

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b) * 100
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// Truncate cuts at a word boundary, rune-safe; exported for app views.
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	cut := string(r[:n-1])
	if i := strings.LastIndexAny(cut, " —-("); i > n/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ") + "…"
}

func sortItemsByDue(items []engine.Item) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].DueAt().Before(items[j-1].DueAt()); j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}
