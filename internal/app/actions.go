package app

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"jarvis/internal/engine"
	"jarvis/internal/store"
)

var domainNames = map[string]bool{
	"hunt": true, "math": true, "dsa": true, "work": true, "research": true,
}

func (a *App) Add(spec string, w io.Writer) error {
	fields := strings.Fields(spec)
	if len(fields) == 0 {
		return fmt.Errorf("usage: add <type> [domain] [est 25m] [due today|tomorrow|mon|by oct31] \"title\"")
	}
	var typ engine.ItemType
	rest := fields
	typ, rest, err := extractType(rest)
	if err != nil {
		return err
	}
	domain := a.guessDomain(rest)
	est := 15
	titleWords := []string{}
	dueDate := time.Time{}

	for i := 0; i < len(rest); i++ {
		f := rest[i]
		lower := strings.ToLower(f)
		switch {
		case strings.HasSuffix(lower, "m") && len(lower) > 1 && isNum(lower[:len(lower)-1]):
			fmt.Sscanf(lower, "%d", &est)
		case lower == "due" || lower == "by" || lower == "on":
			if i+1 < len(rest) {
				dueDate = a.parseDue(rest[i+1])
				i++
			}
		case domainNames[lower]:
			domain = lower
		default:
			titleWords = append(titleWords, f)
		}
	}
	title := strings.Trim(strings.Join(titleWords, " "), "\"'")
	if title == "" {
		return fmt.Errorf("no title given")
	}

	now := a.Now()
	item := a.Sched.NewItem(typ, domain, title, "", est, now)

	switch typ {
	case engine.TypeSLA:
		if dueDate.IsZero() {
			dueDate = now.Add(48 * time.Hour)
		}
		item.SLADue = &dueDate
	case engine.TypeCadence:
		item.PeriodDays = periodFor(title)
	case engine.TypeMilestone:
		if dueDate.IsZero() {
			return fmt.Errorf("milestones need 'by <date>' — e.g. add milestone research \"blog post\" by oct31")
		}
		item.TargetDate = &dueDate
	}
	if err := a.Store.Save(item); err != nil {
		return err
	}
	when := "now"
	switch typ {
	case engine.TypeSLA:
		when = dueDate.Format("Mon Jan 2 15:04")
	case engine.TypeMilestone:
		when = dueDate.Format("Mon Jan 2")
	}
	fmt.Fprintf(w, "added %s [%s/%s] %s — %dm %s\n", typ, domain, item.ID[:6], title, est, whenSuffix(typ, when))
	a.journalSection("log", fmt.Sprintf("added: %s (%s/%s)", title, typ, domain))
	return nil
}

func whenSuffix(typ engine.ItemType, when string) string {
	switch typ {
	case engine.TypeSLA:
		return "· due " + when
	case engine.TypeMilestone:
		return "· by " + when
	}
	return ""
}

func extractType(fields []string) (engine.ItemType, []string, error) {
	if len(fields) == 0 {
		return "", nil, fmt.Errorf("missing type")
	}
	t, err := engine.ParseItemType(fields[0])
	if err != nil {
		return "", nil, fmt.Errorf("type must be one of recall|redo|sla|cadence|milestone")
	}
	return t, fields[1:], nil
}

func (a *App) guessDomain(fields []string) string {
	for _, f := range fields {
		lower := strings.ToLower(strings.Trim(f, "\"'"))
		if domainNames[lower] {
			return lower
		}
	}
	return "research"
}

func isNum(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

func periodFor(title string) int {
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "daily"), strings.Contains(lower, "every day"):
		return 1
	case strings.Contains(lower, "month"):
		return 30
	default:
		return 7
	}
}

func (a *App) parseDue(word string) time.Time {
	now := a.Now()
	lower := strings.ToLower(strings.Trim(word, "\"',"))
	switch lower {
	case "today", "tonight":
		return endOfDay(now)
	case "tomorrow":
		tm := now.AddDate(0, 0, 1)
		return time.Date(tm.Year(), tm.Month(), tm.Day(), 12, 0, 0, 0, now.Location())
	case "monday", "tue", "tuesday", "wed", "wednesday", "thu", "thursday", "fri", "friday", "sat", "saturday", "sun", "sunday":
		target := nextWeekday(now, lower[:3])
		return time.Date(target.Year(), target.Month(), target.Day(), 18, 0, 0, 0, now.Location())
	}
	for _, layout := range []string{"jan2", "oct31"} {
		_ = layout
	}
	if t, ok := parseMonthDay(lower, now); ok {
		return t
	}
	return endOfDay(now)
}

func parseMonthDay(s string, now time.Time) (time.Time, bool) {
	months := map[string]time.Month{
		"jan": time.January, "feb": time.February, "mar": time.March, "apr": time.April,
		"may": time.May, "jun": time.June, "jul": time.July, "aug": time.August,
		"sep": time.September, "sept": time.September, "oct": time.October, "nov": time.November, "dec": time.December,
	}
	if len(s) < 5 {
		return time.Time{}, false
	}
	for pref, m := range months {
		if !strings.HasPrefix(s, pref) {
			continue
		}
		dayStr := s[len(pref):]
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < 1 || day > 31 {
			return time.Time{}, false
		}
		year := now.Year()
		candidate := time.Date(year, m, day, 23, 59, 0, 0, now.Location())
		if candidate.Before(now) {
			candidate = candidate.AddDate(1, 0, 0)
		}
		return candidate, true
	}
	return time.Time{}, false
}

func nextWeekday(now time.Time, prefix string) time.Time {
	for i := 1; i <= 7; i++ {
		d := now.AddDate(0, 0, i)
		if strings.HasPrefix(strings.ToLower(d.Weekday().String()), prefix) {
			return d
		}
	}
	return now
}

func endOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 0, 0, t.Location())
}

func (a *App) Done(query string, w io.Writer) error {
	matches := a.Store.FindByTitle(query)
	if len(matches) == 0 {
		return fmt.Errorf("nothing matches %q", query)
	}
	item := matches[0]
	now := a.Now()
	if item.IsSRS() {
		fmt.Fprintf(w, "%s is a spaced item — grade it instead:\n  'grade %s good' | hard | fail\n", item.Title, item.ID[:6])
		return nil
	}
	if err := a.Sched.Complete(item, now); err != nil {
		return err
	}
	if err := a.Store.Save(item); err != nil {
		return err
	}
	switch item.Type {
	case engine.TypeCadence:
		fmt.Fprintf(w, "✔ %s — streak %d\n", item.Title, item.Streak)
	default:
		fmt.Fprintf(w, "✔ done: %s\n", item.Title)
	}
	log := store.NewLog(a.Cfg.DataDir, "events.jsonl")
	log.Append(store.Event{At: now, Kind: "done:" + string(item.Type), Ref: item.ID, Summary: item.Title})
	a.journalSection("log", "done: "+item.Title)
	return nil
}

func (a *App) Grade(idOrTitle string, gradeWord string, w io.Writer) error {
	matches := a.Store.FindByTitle(idOrTitle)
	var item *engine.Item
	for _, m := range matches {
		if strings.HasPrefix(m.ID, strings.ToLower(strings.TrimSpace(idOrTitle))) && len(idOrTitle) <= 8 {
			item = m
			break
		}
	}
	if item == nil && len(matches) > 0 {
		item = matches[0]
	}
	if item == nil {
		return fmt.Errorf("nothing matches %q", idOrTitle)
	}
	if !item.IsSRS() {
		return fmt.Errorf("%s is not a reviewable item", item.Title)
	}
	g, err := parseGrade(gradeWord)
	if err != nil {
		return err
	}
	return a.applyGrade(item, g, w)
}

func (a *App) applyGrade(item *engine.Item, g engine.Grade, w io.Writer) error {
	now := a.Now()
	if err := a.Sched.Review(item, g, now); err != nil {
		return err
	}
	if err := a.Store.Save(item); err != nil {
		return err
	}
	entry := store.ReviewEntry{
		At: now, ItemID: item.ID, ItemType: item.Type, Domain: item.Domain,
		Title: item.Title, Grade: int(g), Stability: item.Stability,
		Due: item.Due, ScheduledDays: item.ScheduledDays,
	}
	store.NewLog(a.Cfg.DataDir, "review-log.jsonl").Append(entry)
	next := item.Due.Format("Mon Jan 2")
	if now.Sub(item.Due) < 24*time.Hour && item.Due.Sub(now) < 24*time.Hour {
		next = item.Due.Format("15:04 today")
	} else if item.Due.Before(now.Add(time.Hour)) {
		next = "soon"
	}
	fmt.Fprintf(w, "graded %s → %s · next %s\n", gradeWordName(g), truncateTitle(item.Title), next)
	return nil
}

func truncateTitle(s string) string {
	if len(s) > 44 {
		return s[:41] + "..."
	}
	return s
}

func parseGrade(word string) (engine.Grade, error) {
	word = strings.ToLower(strings.TrimSpace(word))
	switch word {
	case "1", "again", "fail", "failed":
		return engine.GradeAgain, nil
	case "2", "hard", "partial":
		return engine.GradeHard, nil
	case "3", "good", "pass", "passed", "ok", "y", "yes":
		return engine.GradeGood, nil
	case "4", "easy":
		return engine.GradeEasy, nil
	}
	return 0, fmt.Errorf("grade must be 1-4 or again|hard|good|easy")
}

func gradeWordName(g engine.Grade) string {
	switch g {
	case engine.GradeAgain:
		return "fail"
	case engine.GradeHard:
		return "hard"
	case engine.GradeGood:
		return "pass"
	case engine.GradeEasy:
		return "easy"
	}
	return "?"
}
