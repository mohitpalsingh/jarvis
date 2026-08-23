package app

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

var domainNames = map[string]bool{
	"hunt": true, "math": true, "dsa": true, "work": true, "research": true,
}

func (a *App) Add(spec string, w io.Writer) error {
	fields, quoted := tokenizeRespectingQuotes(spec)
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
	titleQuoted := []string{}
	dueDate := time.Time{}

	for i := 0; i < len(rest); i++ {
		f := rest[i]
		if quoted[i] {
			titleQuoted = append(titleQuoted, f)
			continue
		}
		lower := strings.ToLower(f)
		switch {
		case strings.HasSuffix(lower, "m") && len(lower) > 1 && isNum(lower[:len(lower)-1]):
			fmt.Sscanf(lower, "%d", &est)
		case (lower == "due" || lower == "by" || lower == "on"):
			if i+1 >= len(rest) {
				return fmt.Errorf("%q needs a date after it", lower)
			}
			parsed, ok := parseDueWord(rest[i+1], a.Now())
			if !ok {
				return fmt.Errorf("could not parse date %q", rest[i+1])
			}
			dueDate = parsed
			i++
		case domainNames[lower]:
			domain = lower
		default:
			titleWords = append(titleWords, f)
		}
	}
	title := strings.Join(titleQuoted, " ")
	if title == "" {
		title = strings.Join(titleWords, " ")
	}
	title = strings.Trim(title, "\"'")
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

func tokenizeRespectingQuotes(spec string) ([]string, map[int]bool) {
	var fields []string
	quotedFlags := map[int]bool{}
	var cur strings.Builder
	inQuote := false
	startIdx := 0
	hasContent := false
	flush := func() {
		if cur.Len() > 0 {
			fields = append(fields, strings.Trim(cur.String(), "\"'"))
			quotedFlags[len(fields)-1] = inQuote && hasQuote(cur.String())
		}
		cur.Reset()
	}
	_ = startIdx
	_ = hasContent
	for _, r := range spec {
		switch {
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case r == ' ' && !inQuote:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return fields, quotedFlags
}

func hasQuote(s string) bool { return strings.ContainsAny(s, "\"'") }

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

func (a *App) parseDueUnused() {}

var monthPrefixes = []struct {
	prefix string
	month  time.Month
}{
	{"january", time.January}, {"jan", time.January},
	{"february", time.February}, {"feb", time.February},
	{"march", time.March}, {"mar", time.March},
	{"april", time.April}, {"apr", time.April},
	{"may", time.May},
	{"june", time.June}, {"jun", time.June},
	{"july", time.July}, {"jul", time.July},
	{"august", time.August}, {"aug", time.August},
	{"september", time.September}, {"sept", time.September}, {"sep", time.September},
	{"october", time.October}, {"oct", time.October},
	{"november", time.November}, {"nov", time.November},
	{"december", time.December}, {"dec", time.December},
}

func parseDueWord(word string, now time.Time) (time.Time, bool) {
	lower := strings.ToLower(strings.Trim(word, "\"',"))
	switch lower {
	case "today", "tonight":
		return endOfDay(now), true
	case "tomorrow":
		tm := now.AddDate(0, 0, 1)
		return time.Date(tm.Year(), tm.Month(), tm.Day(), 12, 0, 0, 0, now.Location()), true
	case "monday", "mon", "tuesday", "tue", "wednesday", "wed", "thursday", "thu",
		"friday", "fri", "saturday", "sat", "sunday", "sun":
		target := nextWeekday(now, lower[:3])
		return time.Date(target.Year(), target.Month(), target.Day(), 18, 0, 0, 0, now.Location()), true
	}
	for _, mp := range monthPrefixes {
		if !strings.HasPrefix(lower, mp.prefix) || len(lower) == len(mp.prefix) {
			continue
		}
		dayStr := lower[len(mp.prefix):]
		if len(dayStr) > 2 {
			continue
		}
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < 1 || day > 31 {
			continue
		}
		year := now.Year()
		candidate := time.Date(year, mp.month, day, 23, 59, 0, 0, now.Location())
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

func (a *App) resolveItem(idOrTitle string) *engine.Item {
	q := strings.ToLower(strings.TrimSpace(idOrTitle))
	if q == "" {
		return nil
	}
	if item, ok := a.Store.Get(q); ok {
		return item
	}
	for _, i := range a.Store.All() {
		if strings.HasPrefix(i.ID, q) {
			return i
		}
	}
	matches := a.Store.FindByTitle(idOrTitle)
	if len(matches) > 0 {
		return matches[0]
	}
	return nil
}

func (a *App) Done(query string, w io.Writer) error {
	item := a.resolveItem(query)
	if item == nil {
		return fmt.Errorf("nothing matches %q", query)
	}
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
	item := a.resolveItem(idOrTitle)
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
	a.warnFastRedoGrade(item, g, w)
	return a.applyGrade(item, g, w)
}

// warnFastRedoGrade flags suspiciously fast passes on offline grading, where
// no session timer exists — the timing proxy is the gap since the item was
// last reviewed/shown.
func (a *App) warnFastRedoGrade(item *engine.Item, g engine.Grade, w io.Writer) {
	if !item.IsSRS() || g < engine.GradeGood || item.EstMinutes <= 0 {
		return
	}
	ref := a.Now()
	if item.LastReview != nil {
		ref = *item.LastReview
	}
	spent := a.Now().Sub(ref)
	threshold := time.Duration(item.EstMinutes) * time.Minute * 6 / 10
	if spent < threshold && item.Reps > 0 {
		fmt.Fprintf(w, "note: only %s since this drill was last shown (est %dm) — grade honestly\n",
			spent.Round(time.Second), item.EstMinutes)
	}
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
	r := []rune(s)
	if len(r) <= 44 {
		return s
	}
	return string(r[:41]) + "..."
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
