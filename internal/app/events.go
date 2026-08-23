package app

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

const cramThreshold = 0.80

func (a *App) EventAdd(spec string, w io.Writer) error {
	fields := strings.Fields(spec)
	if len(fields) < 2 {
		return fmt.Errorf("usage: event add <name...> on <date> [domains hunt,math]")
	}
	nameWords, rest := splitOnKeyword(fields, []string{"on", "at", "by"})
	if len(rest) == 0 {
		return fmt.Errorf("missing date — e.g. event add salesforce-loop on fri")
	}
	dateStr := rest[0]
	when, ok := parseDueWord(dateStr, a.Now())
	if !ok {
		return fmt.Errorf("could not parse date %q (try today|tomorrow|mon|oct31)", dateStr)
	}
	var domains []string
	for i := 0; i < len(rest[1:]); i++ {
		part := strings.ToLower(rest[1+i])
		if part == "domains" || part == "domain" {
			continue
		}
		for _, sub := range strings.Split(part, ",") {
			if sub == "" {
				continue
			}
			if !domainNames[sub] {
				return fmt.Errorf("unknown domain %q — use hunt|math|dsa|work|research", sub)
			}
			domains = append(domains, sub)
		}
	}
	ev := store.PrepEvent{
		ID:        engine.NewID()[:8],
		Name:      strings.Join(nameWords, " "),
		Date:      when,
		Domains:   domains,
		CreatedAt: a.Now(),
	}
	if ev.Name == "" {
		return fmt.Errorf("event needs a name")
	}
	if err := a.PrepEvents.Append(ev); err != nil {
		return err
	}
	fmt.Fprintf(w, "event '%s' → %s", ev.Name, when.Format("Mon Jan 2 15:04"))
	if len(domains) > 0 {
		fmt.Fprintf(w, " · domains %s", strings.Join(domains, ","))
	}
	fmt.Fprintln(w)
	return nil
}

func splitOnKeyword(fields, keywords []string) ([]string, []string) {
	for i, f := range fields {
		lower := strings.ToLower(f)
		for _, kw := range keywords {
			if lower == kw {
				return fields[:i], fields[i+1:]
			}
		}
	}
	return fields, nil
}

func (a *App) EventList(w io.Writer) error {
	events, err := a.PrepEvents.ReadAll()
	if err != nil {
		return err
	}
	now := a.Now()
	shown := 0
	for _, e := range events {
		if e.Done || e.Date.Before(now.AddDate(0, 0, -1)) {
			continue
		}
		days := calendarDaysTo(e.Date, now)
		domains := "all"
		if len(e.Domains) > 0 {
			domains = strings.Join(e.Domains, ",")
		}
		fmt.Fprintf(w, " %-22s %s (%dd) [%s] %s\n", truncateTitle(e.Name), e.Date.Format("Mon Jan 2"), days, domains, e.ID)
		shown++
	}
	if shown == 0 {
		fmt.Fprintln(w, "no upcoming events — add with: event add <name> on <date>")
	}
	return nil
}

func (a *App) EventDone(name string, w io.Writer) error {
	events, err := a.PrepEvents.ReadAll()
	if err != nil {
		return err
	}
	found := false
	for i := range events {
		if matchEvent(events[i], name) {
			events[i].Done = true
			found = true
		}
	}
	if !found {
		return fmt.Errorf("no event matching %q", name)
	}
	if err := a.PrepEvents.Rewrite(events); err != nil {
		return err
	}
	fmt.Fprintf(w, "✔ event closed: %s\n", name)
	return nil
}

func matchEvent(e store.PrepEvent, query string) bool {
	q := strings.ToLower(query)
	return strings.EqualFold(e.Name, query) || strings.Contains(strings.ToLower(e.Name), q) || strings.HasPrefix(e.ID, q)
}

func calendarDaysTo(target, from time.Time) int {
	tz, mz, dz := target.Date()
	fz, mz2, dz2 := from.Date()
	t := time.Date(tz, mz, dz, 0, 0, 0, 0, target.Location())
	f := time.Date(fz, mz2, dz2, 0, 0, 0, 0, from.Location())
	return int(t.Sub(f).Hours() / 24)
}

type ForecastEntry struct {
	Item           *engine.Item
	Retrievability float64
}

// ForecastFor returns srs items that will have decayed below cramThreshold by
// the event date. Domains filter applies only if the event declares domains.
func (a *App) ForecastFor(ev store.PrepEvent) []ForecastEntry {
	var out []ForecastEntry
	for _, item := range a.Store.All() {
		if !item.IsSRS() || item.Reps == 0 || item.IsDone() {
			continue
		}
		if len(ev.Domains) > 0 && !containsFold(ev.Domains, item.Domain) {
			continue
		}
		rAtEvent, ok := a.Sched.Retrievability(item, ev.Date)
		if !ok {
			continue
		}
		if rAtEvent < cramThreshold {
			out = append(out, ForecastEntry{Item: item, Retrievability: rAtEvent})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Retrievability < out[j].Retrievability })
	return out
}

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

func (a *App) Cram(name string, w io.Writer, readLine func() (string, bool)) error {
	a.EnterSession()
	defer a.ExitSession()
	ev, err := a.PrepEvents.FindByName(name)
	if err != nil {
		return err
	}
	if ev == nil {
		return fmt.Errorf("no event matching %q", name)
	}
	entries := a.ForecastFor(*ev)
	if len(entries) == 0 {
		fmt.Fprintf(w, "'%s': nothing will have decayed below %.0f%% — you're covered\n", ev.Name, cramThreshold*100)
		return nil
	}
	days := calendarDaysTo(ev.Date, a.Now())
	fmt.Fprintf(w, "CRAM for '%s' (%s, %dd out) · %d items decaying below %.0f%%\ngrades: 1 fail / 2 hard / 3 pass / 4 easy\n\n",
		ev.Name, ev.Date.Format("Mon Jan 2"), days, len(entries), cramThreshold*100)

	graded := 0
	for idx, fe := range entries {
		item := fe.Item
		shownAt := a.Now()
		fmt.Fprintf(w, "[%d/%d] %s [%s/%s] · predicted %.0f%% at event\n", idx+1, len(entries), item.Title, item.Domain, item.Type, fe.Retrievability*100)
		if item.Type == engine.TypeRedo && item.EstMinutes > 0 {
			a.SetDrill(item)
		}
		if item.Body != "" {
			fmt.Fprintf(w, "%s\n", indent(item.Body))
		}
		fmt.Fprint(w, "grade: ")
		line, ok := readLine()
		if !ok {
			a.ClearDrill()
			fmt.Fprintf(w, "\ninput closed — stopping session (%d/%d graded)\n", graded, len(entries))
			return nil
		}
		g, err := parseGrade(line)
		if err != nil {
			fmt.Fprintf(w, "skipped\n")
			a.ClearDrill()
			continue
		}
		if g >= engine.GradeGood && !a.confirmRedoEffort(item, shownAt, w, func() (string, bool) {
			return readLine()
		}) {
			g = engine.GradeHard
			fmt.Fprintln(w, "downgraded to hard (fast pass)")
		}
		a.ClearDrill()
		if err := a.applyGrade(item, g, w); err != nil {
			return err
		}
		graded++
	}
	a.journalSection("cram", fmt.Sprintf("%s: %d items drilled", ev.Name, graded))
	return nil
}

// UpcomingForecastSummaries feeds the briefing.
func (a *App) UpcomingForecastSummaries() []string {
	events, err := a.PrepEvents.ReadAll()
	if err != nil {
		return nil
	}
	now := a.Now()
	var lines []string
	for _, ev := range events {
		if ev.Done {
			continue
		}
		days := calendarDaysTo(ev.Date, now)
		if days < 0 || days > 7 {
			continue
		}
		atRisk := len(a.ForecastFor(ev))
		scope := "all items"
		if len(ev.Domains) > 0 {
			scope = strings.Join(ev.Domains, "/")
		}
		if atRisk > 0 {
			lines = append(lines, fmt.Sprintf("before '%s' (%dd): %d %s decay below %.0f%% — 'cram %s'",
				truncateTitle(ev.Name), days, atRisk, scope, cramThreshold*100, firstWords(ev.Name, 3)))
		} else {
			lines = append(lines, fmt.Sprintf("before '%s' (%dd): coverage solid", truncateTitle(ev.Name), days))
		}
	}
	return lines
}
