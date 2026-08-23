package app

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/sync"
)

func (a *App) Cal(path string, w io.Writer) ([]sync.CalendarEvent, error) {
	if path == "" {
		path = a.Cfg.CalendarICSURL
		if path != "" && strings.HasPrefix(path, "http") {
			return nil, fmt.Errorf("remote ICS fetch not enabled — download the file and pass its path")
		}
	}
	if path == "" {
		return nil, fmt.Errorf("usage: cal <path-to.ics>")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	events, err := sync.ParseICS(string(raw))
	if err != nil {
		return nil, err
	}
	now := a.Now()
	var upcoming []sync.CalendarEvent
	for _, e := range events {
		if e.Start.After(now.AddDate(0, 0, -1)) {
			upcoming = append(upcoming, e)
		}
	}
	sort.Slice(upcoming, func(i, j int) bool { return upcoming[i].Start.Before(upcoming[j].Start) })

	fmt.Fprintf(w, "CALENDAR · %d upcoming of %d parsed\n", len(upcoming), len(events))
	for i, e := range upcoming {
		fmt.Fprintf(w, " %2d  %s  %s\n", i, e.Start.Format("Mon Jan 2 15:04"), truncateTitle(e.Summary))
	}
	return upcoming, nil
}

func (a *App) CalImport(arg string, w io.Writer) error {
	fields := strings.Fields(arg)
	if len(fields) < 2 {
		return fmt.Errorf("usage: cal import <index> <path.ics> [domain]")
	}
	idx := 0
	domain := "research"
	path := fields[1]
	if len(fields) > 2 {
		domain = fields[2]
		if !domainNames[domain] {
			return fmt.Errorf("domain must be hunt|math|dsa|work|research")
		}
	}
	events, err := a.Cal(path, io.Discard)
	if err != nil {
		return err
	}
	for _, c := range fields[0] {
		if c < '0' || c > '9' {
			return fmt.Errorf("index must be numeric")
		}
		idx = idx*10 + int(c-'0')
	}
	if idx >= len(events) {
		return fmt.Errorf("index %d out of range (%d upcoming)", idx, len(events))
	}
	ev := events[idx]
	now := a.Now()
	item := a.Sched.NewItem(engine.TypeMilestone, domain, ev.Summary, "imported from calendar "+path, 60, now)
	t := ev.Start
	item.TargetDate = &t
	if err := a.Store.Save(item); err != nil {
		return err
	}
	fmt.Fprintf(w, "imported milestone: %s [%s] by %s\n", truncateTitle(ev.Summary), domain, t.Format("Mon Jan 2"))
	return nil
}
