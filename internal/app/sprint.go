package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Sprint temporarily raises desired retention for the domains of one event —
// exam-sprint mode. It lives in its own state file so it survives restarts
// and expires automatically when the event passes.
type Sprint struct {
	EventName string    `json:"event"`
	Domains   []string  `json:"domains"`
	Until     time.Time `json:"until"`
}

func (a *App) sprintPath() string {
	return filepath.Join(a.Cfg.DataDir, "state", "sprint.json")
}

func (a *App) loadSprint() *Sprint {
	raw, err := os.ReadFile(a.sprintPath())
	if err != nil {
		return nil
	}
	var s Sprint
	if json.Unmarshal(raw, &s) != nil {
		return nil
	}
	if !time.Now().Before(s.Until) {
		return nil // expired — retention falls back automatically
	}
	return &s
}

func (a *App) SprintStart(eventQuery string, w io.Writer) error {
	ev, err := a.PrepEvents.FindByName(eventQuery)
	if err != nil || ev == nil {
		return fmt.Errorf("no upcoming event matching %q — register with 'event add' first", eventQuery)
	}
	domains := ev.Domains
	if len(domains) == 0 {
		return fmt.Errorf("event %q has no domains; re-add with 'domains hunt,math'", ev.Name)
	}
	current := effectiveRetention(a.Cfg)

	tuning := map[string]float64{}
	if raw, err := os.ReadFile(filepath.Join(a.Cfg.DataDir, "state", "tuning.json")); err == nil {
		json.Unmarshal(raw, &tuning)
	}
	boosted := []string{}
	for _, d := range domains {
		t := current[d] + 0.05
		if t > 0.95 {
			t = 0.95
		}
		if t <= current[d] {
			continue
		}
		tuning[d] = t
		boosted = append(boosted, fmt.Sprintf("%s→%.2f", d, t))
	}
	if len(boosted) == 0 {
		fmt.Fprintf(w, "'%s' domains are already at max sprint retention\n", ev.Name)
		return nil
	}
	b, _ := json.MarshalIndent(tuning, "", "  ")
	stateDir := filepath.Join(a.Cfg.DataDir, "state")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(stateDir, "tuning.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(stateDir, "tuning.json")); err != nil {
		return err
	}

	s := Sprint{EventName: ev.Name, Domains: domains, Until: ev.Date}
	sb, _ := json.MarshalIndent(s, "", "  ")
	stmp := a.sprintPath() + ".tmp"
	if err := os.WriteFile(stmp, sb, 0o644); err != nil {
		return err
	}
	if err := os.Rename(stmp, a.sprintPath()); err != nil {
		return err
	}

	fmt.Fprintf(w, "⚡ SPRINT '%s' until %s · %s (active from next launch)\n",
		ev.Name, ev.Date.Format("Mon Jan 2"), strings.Join(boosted, ", "))
	a.journalSection("sprint", "started for "+ev.Name)
	return nil
}

func (a *App) SprintStop(w io.Writer) error {
	s := a.loadSprint()
	tuning := map[string]float64{}
	if raw, err := os.ReadFile(filepath.Join(a.Cfg.DataDir, "state", "tuning.json")); err == nil {
		json.Unmarshal(raw, &tuning)
	}
	name := ""
	if s != nil {
		name = s.EventName
		for _, d := range s.Domains {
			delete(tuning, d)
		}
		b, _ := json.MarshalIndent(tuning, "", "  ")
		if err := os.WriteFile(filepath.Join(a.Cfg.DataDir, "state", "tuning.json"), b, 0o644); err != nil {
			return err
		}
		os.Remove(a.sprintPath())
	}
	fmt.Fprintf(w, "sprint '%s' ended — retention restored to configured values\n", name)
	return nil
}

func (a *App) SprintStatus(w io.Writer) {
	s := a.loadSprint()
	if s == nil {
		return
	}
	days := int(time.Until(s.Until).Hours() / 24)
	fmt.Fprintf(w, "⚡ SPRINT '%s' · %dd left · domains %s · reviews sharpened\n",
		s.EventName, days, strings.Join(s.Domains, ","))
}
