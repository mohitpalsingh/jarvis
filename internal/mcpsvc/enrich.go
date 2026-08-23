package mcpsvc

import (
	"fmt"
	"strings"
)

type promptDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Arguments   []promptArg `json:"arguments,omitempty"`
	Template    func(args map[string]string) string
}

type promptArg struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

func (s *Server) resources() []map[string]any {
	return []map[string]any{
		{"uri": "jarvis://briefing", "name": "Today's briefing", "mimeType": "text/plain", "description": "Full daily briefing: actions, due reviews, forecast, pipeline, streaks, milestones"},
		{"uri": "jarvis://funnel", "name": "Hunt funnel analytics", "mimeType": "text/plain", "description": "Weekly movement, outcome mix, response latency, warm channels"},
		{"uri": "jarvis://sprint", "name": "Sprint status", "mimeType": "text/plain", "description": "Active exam-sprint scope and remaining days"},
		{"uri": "jarvis://journal", "name": "Today's journal", "mimeType": "text/plain", "description": "Everything logged today: briefings, reviews, syncs, notes on progress"},
	}
}

func (s *Server) readResource(uri string) (string, error) {
	var b strings.Builder
	switch uri {
	case "jarvis://briefing":
		s.App.Briefing(&b)
	case "jarvis://funnel":
		if err := s.App.FunnelAnalytics(&b); err != nil {
			return "", err
		}
	case "jarvis://sprint":
		s.App.SprintStatus(&b)
		if b.Len() == 0 {
			b.WriteString("no sprint active")
		}
	case "jarvis://journal":
		if err := s.App.JournalTail(&b); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unknown resource %q", uri)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func (s *Server) prompts() []map[string]any {
	return []map[string]any{
		{
			"name":        "prep-me-for",
			"description": "Build a targeted prep plan for a registered event: cram list, weak-area drills, company intel",
			"arguments":   []promptArg{{Name: "event", Description: "event name or prefix", Required: true}},
		},
		{
			"name":        "plan-my-week",
			"description": "Turn the weekly report + workload forecast into a concrete day-by-day plan inside the time budget",
		},
		{
			"name":        "weekly-review",
			"description": "Coach-style review of the week: what decayed, what shipped, what to change",
		},
	}
}

func (s *Server) getPrompt(name string, args map[string]string) ([]map[string]any, error) {
	arg := func(k string) string { return args[k] }
	var user string
	switch name {
	case "prep-me-for":
		ev := arg("event")
		if ev == "" {
			return nil, fmt.Errorf("missing 'event' argument")
		}
		var b strings.Builder
		s.App.Briefing(&b)
		user = fmt.Sprintf("Event: %s\n\nCurrent state:\n%s\n\nProduce: (1) what will have decayed by then and the exact cram order, (2) which domains to prioritize per day until the date, (3) what NOT to study. Be specific with item titles from the data.", ev, b.String())
	case "plan-my-week":
		week, weekErr := s.App.WeekToString()
		if weekErr != nil {
			return nil, weekErr
		}
		user = fmt.Sprintf("Here is my weekly report:\n%s\n\nProduce a day-by-day plan for the next 7 days that fits 90 min/day, prioritizing overdue SLAs, event-boosted domains, and the biggest retention gaps.", week)
	case "weekly-review":
		var sb strings.Builder
		s.App.Scoreboard(&sb)
		wk, wkErr := s.App.WeekToString()
		if wkErr != nil {
			return nil, wkErr
		}
		user = fmt.Sprintf("Scoreboard:\n%s\n\nWeek:\n%s\n\nAct as a demanding coach: 3 things done well, 3 failures with causes, 1 concrete change for next week.", sb.String(), wk)
	default:
		return nil, fmt.Errorf("unknown prompt %q", name)
	}
	return []map[string]any{
		{"role": "user", "content": map[string]string{"type": "text", "text": user}},
	}, nil
}

// ContextPack is the single-call payload an LLM needs to be useful.
type contextPack struct {
	Briefing  string   `json:"briefing"`
	Funnel    string   `json:"funnel"`
	Sprint    string   `json:"sprint"`
	Decaying  []string `json:"decaying_soon"`
	OpenLoops int      `json:"open_loops"`
}

func (s *Server) contextPack() (*contextPack, error) {
	var brief strings.Builder
	s.App.Briefing(&brief)
	var funnel strings.Builder
	if err := s.App.FunnelAnalytics(&funnel); err != nil {
		funnel.WriteString("unavailable")
	}
	sprintRaw := strings.Builder{}
	s.App.SprintStatus(&sprintRaw)
	sprint := sprintRaw.String()
	if strings.TrimSpace(sprint) == "" {
		sprint = "none"
	}
	pack := &contextPack{Briefing: brief.String(), Funnel: funnel.String(), Sprint: sprint}
	for _, line := range s.App.UpcomingForecastSummaries() {
		pack.Decaying = append(pack.Decaying, line)
	}
	snap := s.App.SnapshotForAI()
	pack.OpenLoops = len(snap.Queue) + len(snap.Slipped) + len(snap.SLAs)
	return pack, nil
}
