package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// Debrief captures what actually happened in one interview round — the data
// that turns real loops into targeted drills instead of vague anxiety.
type Debrief struct {
	ID        string    `json:"id"`
	Company   string    `json:"company"`
	Round     string    `json:"round"`
	Date      time.Time `json:"date"`
	GoingWell []string  `json:"went_well,omitempty"`
	Missed    []string  `json":"missed,omitempty"` // topics/questions that were missed
	SelfGrade int       `json:"self_grade"`        // 1-5
	Notes     string    `json:"notes,omitempty"`
}

func (a *App) debriefsPath() string {
	return filepath.Join(a.Cfg.DataDir, "state", "debriefs.jsonl")
}

// DebriefAdd records a debrief and auto-generates redo drills for every
// missed topic — the hunt→learning feedback loop.
func (a *App) DebriefAdd(company, round string, grade int, missed []string, notes string, w io.Writer) error {
	if company == "" {
		return fmt.Errorf("company required")
	}
	if grade < 1 || grade > 5 {
		return fmt.Errorf("self grade must be 1-5")
	}
	now := a.Now()
	d := Debrief{
		ID: engine.NewID()[:8], Company: company, Round: round,
		Date: now, SelfGrade: grade, Missed: missed, Notes: notes,
	}
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(a.debriefsPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	fmt.Fprintf(f, "%s\n", b)
	f.Close()

	generated := 0
	for _, m := range missed {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		item := a.Sched.NewItem(engine.TypeRedo, "dsa", "Drill: "+m, fmt.Sprintf("Missed in %s %s round (%s). Re-solve from blank file.", company, round, now.Format("Jan 2")), 30, now)
		item.Tags = append(item.Tags, "debrief", strings.ToLower(company))
		if err := a.Store.Save(item); err == nil {
			generated++
		}
	}

	fmt.Fprintf(w, "debrief logged: %s %s · self-grade %d/5\n", company, round, grade)
	if generated > 0 {
		fmt.Fprintf(w, "generated %d weakness drill(s) — they enter the review queue immediately\n", generated)
	}
	a.journalSection("debrief", fmt.Sprintf("%s %s · grade %d/5 · %d misses", company, round, grade, len(missed)))
	return nil
}

// DebriefList renders recent debriefs with miss-topic frequency — the pattern
// detector across rounds.
func (a *App) DebriefList(w io.Writer) error {
	debriefs, err := a.loadDebriefs()
	if err != nil || len(debriefs) == 0 {
		fmt.Fprintln(w, "no debriefs yet — capture after every real round: 'debrief <company> <round> <grade>'")
		return nil
	}
	missCount := map[string]int{}
	for _, d := range debriefs {
		for _, m := range d.Missed {
			missCount[strings.ToLower(strings.TrimSpace(m))]++
		}
	}
	type missFreq struct {
		topic string
		n     int
	}
	var freqs []missFreq
	for t, n := range missCount {
		freqs = append(freqs, missFreq{t, n})
	}
	sort.Slice(freqs, func(i, j int) bool { return freqs[i].n > freqs[j].n })

	fmt.Fprintf(w, "DEBRIEFS (%d)\n", len(debriefs))
	for _, d := range debriefs {
		fmt.Fprintf(w, " %-12s %-18s grade %d/5 · %d missed\n",
			d.Company, d.Round, d.SelfGrade, len(d.Missed))
		for _, m := range d.Missed {
			fmt.Fprintf(w, "   ✗ %s\n", m)
		}
	}
	if len(freqs) > 0 {
		fmt.Fprintln(w, "\nREPEATED WEAKNESSES (fix these first):")
		shown := 0
		for _, f := range freqs {
			if f.n < 2 || shown >= 5 {
				continue
			}
			fmt.Fprintf(w, " ⚠ %s — missed in %d rounds\n", f.topic, f.n)
			shown++
		}
	}
	return nil
}

func (a *App) loadDebriefs() ([]Debrief, error) {
	raw, err := os.ReadFile(a.debriefsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Debrief
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var d Debrief
		if json.Unmarshal([]byte(line), &d) == nil {
			out = append(out, d)
		}
	}
	return out, nil
}

func sortSlice(n int, less func(i, j int) bool) {
	for i := 1; i < n; i++ {
		for j := i; j > 0 && less(j, j-1); j-- {
		}
	}
}

// DebriefFromArgs parses: <company> <round words...> <grade> [missed: a; b]
func (a *App) DebriefFromArgs(args string, w io.Writer) error {
	header := strings.TrimSpace(args)
	missed := []string{}
	if idx := strings.Index(header, "missed:"); idx >= 0 {
		for _, t := range strings.Split(header[idx+len("missed:"):], ";") {
			if tt := strings.TrimSpace(t); tt != "" {
				missed = append(missed, tt)
			}
		}
		header = strings.TrimSpace(header[:idx])
	}
	fields := strings.Fields(header)
	if len(fields) < 3 {
		return fmt.Errorf("usage: debrief <company> <round> <grade 1-5> [missed: a; b]")
	}
	company := fields[0]
	var grade int
	if _, err := fmt.Sscanf(fields[len(fields)-1], "%d", &grade); err != nil {
		return fmt.Errorf("grade must be a number, got %q", fields[len(fields)-1])
	}
	if grade < 1 || grade > 5 {
		return fmt.Errorf("grade must be 1-5")
	}
	round := strings.Join(fields[1:len(fields)-1], " ")
	return a.DebriefAdd(company, round, grade, missed, "", w)
}
