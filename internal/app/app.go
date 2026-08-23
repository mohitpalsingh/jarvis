package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/brain"
	"github.com/mohitpalsingh/jarvis/internal/brief"
	"github.com/mohitpalsingh/jarvis/internal/config"
	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/lock"
	"github.com/mohitpalsingh/jarvis/internal/store"
	"github.com/mohitpalsingh/jarvis/internal/sync"
)

type App struct {
	Cfg        *config.Config
	Sched      *engine.Scheduler
	Store      *store.Store
	Brain      *brain.Brain
	Pipeline   *sync.Pipeline
	PrepEvents *store.PrepEventLog
	Mail       sync.MailClient
	FileLock   *lock.FileLock
	AlertBell  bool
	Notifier   Notifier
	inSession  atomic.Int32
	drill      drillTracker
	Now        func() time.Time
}

// EnterSession marks an interactive grading session as active so TUI input
// can be bridged to it instead of routed as new commands.
func (a *App) EnterSession()   { a.inSession.Add(1) }
func (a *App) ExitSession()    { a.inSession.Add(-1) }
func (a *App) InSession() bool { return a.inSession.Load() > 0 }

func New(cfg *config.Config) (*App, error) {
	fileLock, err := lock.Acquire(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	sched := engine.NewScheduler(effectiveRetention(cfg))
	st, err := store.Open(cfg.DataDir, sched)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	a := &App{
		Cfg:        cfg,
		Sched:      sched,
		Store:      st,
		Brain:      brain.New(cfg.DataDir, st, sched),
		Pipeline:   sync.NewPipeline(cfg.DataDir),
		PrepEvents: store.NewPrepEventLog(cfg.DataDir),
		FileLock:   fileLock,
		Now:        time.Now,
	}
	if cfg.HasGmail() {
		a.Mail = &sync.GmailClient{Host: cfg.GmailHost, User: cfg.GmailUser, Password: cfg.GmailAppPassword}
	}
	if runtime.GOOS == "darwin" {
		a.Notifier = OsaScriptNotifier
	}
	a.loadWeights()
	return a, nil
}

// effectiveRetention: .env defaults overlaid with tuning.json overrides,
// clamped once here so every consumer sees sane values.
func effectiveRetention(cfg *config.Config) map[string]float64 {
	out := map[string]float64{}
	for d, r := range cfg.Retention {
		out[d] = r
	}
	raw, err := os.ReadFile(filepath.Join(cfg.DataDir, "state", "tuning.json"))
	if err != nil {
		return out
	}
	var overrides map[string]float64
	if json.Unmarshal(raw, &overrides) == nil {
		for d, r := range overrides {
			if r >= 0.5 && r < 1.0 {
				out[d] = r
			}
		}
	}
	return out
}

func (a *App) effectiveRetention() map[string]float64 {
	return effectiveRetention(a.Cfg)
}

func (a *App) greeting() string {
	h := a.Now().Hour()
	switch {
	case h < 12:
		return "☀ Good morning"
	case h < 17:
		return "◐ Good afternoon"
	default:
		return "☾ Good evening"
	}
}

func (a *App) streaks() brief.Streaks {
	s := brief.Streaks{ReferralGoal: 5}
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err == nil {
		days := map[string]bool{}
		for _, e := range entries {
			days[e.At.Format("2006-01-02")] = true
		}
		streak := 0
		day := a.Now()
		if !days[day.Format("2006-01-02")] {
			day = day.AddDate(0, 0, -1)
		}
		for days[day.Format("2006-01-02")] {
			streak++
			day = day.AddDate(0, 0, -1)
		}
		s.ReviewDays = streak
	}
	for _, c := range a.Store.All() {
		if c.Type == engine.TypeCadence && hasTag(c, "referral") {
			s.Referrals = c.Streak
		}
		if c.Type == engine.TypeCadence && hasTag(c, "floor") {
			s.Floor = c.Streak
		}
	}
	return s
}

func hasTag(i *engine.Item, tag string) bool {
	for _, t := range i.Tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

func (a *App) snapshot() *engine.Snapshot {
	snap := a.Sched.BuildSnapshot(a.Store.All(), a.Now(), a.Cfg.DailyMinutes)
	a.prioritize(snap)
	return snap
}

func (a *App) Briefing(w io.Writer) {
	a.NotifyIfConfigured()
	in := a.renderBriefing(w)
	a.journalSection("briefing", fmt.Sprintf("%d due · %d committed min", in.Snap.UsedMinutes+len(in.Snap.Slipped), in.Snap.UsedMinutes))
	a.writePromptCache(in.Snap, a.streaks())
}

// writePromptCache feeds the contrib/jarvis-prompt.zsh segment without
// invoking the binary from the shell.
func (a *App) writePromptCache(snap *engine.Snapshot, st brief.Streaks) {
	cache := filepath.Join(os.TempDir(), "jarvis-prompt")
	due := len(snap.Queue)
	content := fmt.Sprintf("%d|%d", due, st.Floor)
	_ = os.WriteFile(cache, []byte(content), 0o644)
}

// renderBriefing composes the briefing without side effects; Briefing wraps
// it with the journal entry.
func (a *App) renderBriefing(w io.Writer) brief.Input {
	in := brief.Input{
		Snap:      a.snapshot(),
		Now:       a.Now(),
		Greeting:  a.greeting(),
		Streaks:   a.streaks(),
		Forecast:  a.UpcomingForecastSummaries(),
		AlertBell: a.AlertBell,
	}
	if apps, err := a.Pipeline.Load(); err == nil && len(apps) > 0 {
		fs := a.Pipeline.Funnel(a.Now())
		in.Funnel = &brief.FunnelStats{
			Applied: fs.Applied, HumanReply: fs.HumanReply,
			ATSReject: fs.ATSReject, Silent14d: fs.Silent14d,
		}
		if events, err := store.NewLog(a.Cfg.DataDir, "events.jsonl").ReadEvents(); err == nil {
			cutoff := a.Now().AddDate(0, 0, -2)
			for i := len(events) - 1; i >= 0 && len(in.Funnel.NewEvents) < 4; i-- {
				e := events[i]
				if e.At.Before(cutoff) {
					break
				}
				switch e.Kind {
				case "interview_invite", "offer", "ats_reject", "application_ack":
					in.Funnel.NewEvents = append(in.Funnel.NewEvents, e)
				}
			}
			if len(in.Funnel.NewEvents) > 0 {
				syncedAt := in.Funnel.NewEvents[0].At
				in.Funnel.SyncedAt = &syncedAt
			}
		}
	}
	brief.Daily(w, in)
	return in
}

func (a *App) journalSection(section, content string) {
	a.Brain.AppendJournal(a.Now(), section, content)
}

// JournalSession records a TUI session transcript summary in the daily
// journal (v0.5: session transcript auto-journaling).
func (a *App) JournalSession(entries int, dur time.Duration) {
	a.journalSection("session", fmt.Sprintf("interactive session · %d interactions · %s", entries, dur))
}

func (a *App) WhatNow(w io.Writer) {
	snap := a.snapshot()
	if len(snap.SLAs) > 0 && snap.SLAs[0].Tier() >= 2 {
		s := snap.SLAs[0]
		fmt.Fprintf(w, "handle this first: %s (overdue %.0fh)\n", s.Item.Title, s.HoursOverdue)
		return
	}
	if len(snap.Queue) == 0 {
		fmt.Fprintln(w, "nothing due — good time for a capture ('note ...') or pulling a future item forward")
		return
	}
	q := snap.Queue[0]
	remaining := a.Cfg.DailyMinutes - snap.UsedMinutes
	if remaining < 0 {
		remaining = 0
	}
	fmt.Fprintf(w, "next up: %s [%s/%s] · %dm (budget left today: %dm)\n",
		q.Item.Title, q.Item.Domain, q.Item.Type, q.Item.EstMinutes, remaining)
	if q.Item.Body != "" {
		fmt.Fprintf(w, "\n%s\n", q.Item.Body)
	}
	fmt.Fprintf(w, "\nwhen finished: 'review' to grade, or 'done %s'\n", firstWords(q.Item.Title, 4))
}

func firstWords(s string, n int) string {
	words := strings.Fields(s)
	if len(words) <= n {
		return s
	}
	return strings.Join(words[:n], " ")
}

func (a *App) Week(w io.Writer) {
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	reviews, err := log.ReadReviews()
	if err != nil {
		fmt.Fprintln(w, "no review history yet")
		return
	}
	brief.Weekly(w, reviews, a.Now(), a.snapshot())
	a.RenderWorkload(w)
}

func (a *App) Stats(w io.Writer) {
	items := a.Store.All()
	byDomain := map[string]int{}
	byType := map[engine.ItemType]int{}
	var rSum float64
	var rCount int
	for _, i := range items {
		byDomain[i.Domain]++
		byType[i.Type]++
		if r, ok := a.Sched.Retrievability(i, a.Now()); ok {
			rSum += r
			rCount++
		}
	}
	fmt.Fprintf(w, "items: %d total", len(items))
	for _, t := range engine.AllTypes {
		if byType[t] > 0 {
			fmt.Fprintf(w, " · %s %d", t, byType[t])
		}
	}
	fmt.Fprintln(w)
	var domains []string
	for d := range byDomain {
		domains = append(domains, d)
	}
	for _, d := range domains {
		fmt.Fprintf(w, "  %-10s %d\n", d, byDomain[d])
	}
	if rCount > 0 {
		fmt.Fprintf(w, "avg retrievability: %.0f%% across %d tracked items\n", rSum/float64(rCount)*100, rCount)
	}
}

// JournalTail renders today's journal (tail) — exported for MCP resources.
func (a *App) JournalTail(w io.Writer) error {
	path := fmt.Sprintf("%s/journal/%s.md", a.Cfg.DataDir, a.Now().Format("2006-01-02"))
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(w, "journal empty today")
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
	return nil
}

// WeekToString renders the weekly report into a string for AI prompts.
func (a *App) WeekToString() (string, error) {
	var b strings.Builder
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	reviews, err := log.ReadReviews()
	if err != nil {
		return "", err
	}
	brief.Weekly(&b, reviews, a.Now(), a.snapshot())
	return b.String(), nil
}

// SnapshotForAI exposes the current scheduling snapshot to the MCP layer.
func (a *App) SnapshotForAI() *engine.Snapshot {
	return a.snapshot()
}
