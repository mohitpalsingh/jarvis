package app

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
	syncpkg "github.com/mohitpalsingh/jarvis/internal/sync"
)

func (a *App) Review(w io.Writer, input *bufio.Reader) error {
	a.EnterSession()
	defer a.ExitSession()
	now := a.Now()
	snap := a.Sched.BuildSnapshot(a.Store.All(), now, a.Cfg.DailyMinutes)
	due := []*engine.Item{}
	for _, q := range snap.Queue {
		if q.Item.IsSRS() {
			due = append(due, q.Item)
		}
	}
	if len(due) == 0 {
		fmt.Fprintln(w, "nothing to review — queue is clear")
		return nil
	}
	fmt.Fprintf(w, "review session · %d items · grades: 1 fail / 2 hard / 3 pass / 4 easy\n\n", len(due))
	for idx, item := range due {
		shownAt := a.Now()
		fmt.Fprintf(w, "[%d/%d] %s [%s/%s]", idx+1, len(due), item.Title, item.Domain, item.Type)
		if item.Type == engine.TypeRedo && item.EstMinutes > 0 {
			fmt.Fprintf(w, " · est %dm — produce it from a blank file", item.EstMinutes)
		}
		fmt.Fprintln(w)
		if item.Type == engine.TypeRedo && item.EstMinutes > 0 {
			a.SetDrill(item)
		}
		if item.Body != "" {
			fmt.Fprintf(w, "%s\n", indent(item.Body))
		}
		fmt.Fprint(w, "show hint? [y/N] ")
		line := readLine(input)
		if strings.HasPrefix(strings.ToLower(line), "y") && item.Body != "" {
			fmt.Fprintf(w, "hint: %s\n", firstLine(item.Body))
		}
		fmt.Fprint(w, "grade: ")
		line = readLine(input)
		g, err := parseGrade(line)
		if err != nil {
			fmt.Fprintf(w, "skipped (%v)\n", err)
			a.ClearDrill()
			continue
		}
		if g >= engine.GradeGood && !a.confirmRedoEffort(item, shownAt, w, func() (string, bool) {
			l, err := input.ReadString('\n')
			if err != nil && l == "" {
				return "", false
			}
			return strings.TrimSpace(l), true
		}) {
			fmt.Fprintln(w, "downgraded to hard")
			g = engine.GradeHard
		}
		a.ClearDrill()
		if err := a.applyGrade(item, g, w); err != nil {
			return err
		}
	}
	fmt.Fprintln(w, "session complete")
	a.journalSection("review", fmt.Sprintf("%d items reviewed", len(due)))
	return nil
}

func readLine(r *bufio.Reader) string {
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

// confirmRedoEffort guards against inflated redo grades: passing a timed
// blank-file drill in less than 60% of its estimate requires confirmation.
func (a *App) confirmRedoEffort(item *engine.Item, shownAt time.Time, w io.Writer, readLine func() (string, bool)) bool {
	if item.Type != engine.TypeRedo || item.EstMinutes <= 0 {
		return true
	}
	spent := a.Now().Sub(shownAt)
	if spent >= time.Duration(item.EstMinutes)*time.Minute*6/10 {
		return true
	}
	fmt.Fprintf(w, " only %s spent (est %dm) — confirm pass? [y/N] ", spent.Round(time.Second), item.EstMinutes)
	answer, ok := readLine()
	if !ok {
		return false
	}
	return strings.HasPrefix(strings.ToLower(answer), "y")
}

func indent(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, l := range lines {
		lines[i] = "    " + l
	}
	return strings.Join(lines, "\n")
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i > 0 {
		return s[:i]
	}
	return s
}

func (a *App) Sync(w io.Writer) error {
	if a.Mail == nil {
		fmt.Fprintln(w, "mail sync not configured — add JARVIS_GMAIL_USER and JARVIS_GMAIL_APP_PASSWORD to .env")
		return nil
	}
	since := a.Now().AddDate(0, 0, -3)
	msgs, err := a.Mail.FetchSince(since)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	newEvents := 0
	unclassified := 0
	log := store.NewLog(a.Cfg.DataDir, "events.jsonl")
	for _, m := range msgs {
		c := syncpkg.Classify(syncpkg.EmailMessage{From: m.From, Subject: m.Subject, Date: m.Date})
		if c.Kind == "other" {
			continue
		}
		if c.Kind != "other" && c.Company == "unknown" {
			unclassified++
			log.Append(store.Event{At: a.Now(), Kind: "unclassified", Ref: m.From, Summary: m.Subject})
			continue
		}
		_, changed, err := a.Pipeline.Apply(c.Kind, c.Company, c.RoleHint, m.Date)
		if err != nil {
			return err
		}
		if changed {
			newEvents++
			fmt.Fprintf(w, "+ %s\n", c.Summary())
			log.Append(store.Event{At: a.Now(), Kind: c.Kind, Ref: c.Company, Summary: c.Summary()})
		}
	}
	fs := a.Pipeline.Funnel(a.Now())
	fmt.Fprintf(w, "synced %d emails · %d pipeline updates · %d in flight · %d human replies · %d rejected · %d silent ≥14d",
		len(msgs), newEvents, fs.Applied, fs.HumanReply, fs.ATSReject, fs.Silent14d)
	if unclassified > 0 {
		fmt.Fprintf(w, " · %d need manual triage (logged to events)", unclassified)
	}
	fmt.Fprintln(w)
	a.journalSection("sync", fmt.Sprintf("%d updates", newEvents))
	return nil
}

func (a *App) Hunt(w io.Writer) {
	apps, err := a.Pipeline.Load()
	if err != nil || len(apps) == 0 {
		fmt.Fprintln(w, "pipeline empty — run 'sync' or seed applications.md")
		return
	}
	fmt.Fprintln(w, "PIPELINE")
	statusIcon := map[string]string{
		"applied": "·", "ack": "·", "silent": "?", "rejected": "✗", "interview": "◉", "offer": "★",
	}
	for _, app := range apps {
		last := "-"
		if app.LastSignal != nil {
			last = app.LastSignal.Format("Jan 2")
		}
		icon := statusIcon[app.Status]
		if icon == "" {
			icon = "·"
		}
		fmt.Fprintf(w, " %s %-10s %s · last signal %s\n", icon, app.Status, truncateTitle(app.Company+" — "+app.Role), last)
	}
	fs := a.Pipeline.Funnel(a.Now())
	fmt.Fprintf(w, "\nfunnel: %d in flight · %d human replies · %d ats rejects · %d silent ≥14d\n",
		fs.Applied, fs.HumanReply, fs.ATSReject, fs.Silent14d)
}

func (a *App) Inbox(w io.Writer) error {
	entries, err := a.Brain.ReadInbox()
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Fprintln(w, "inbox clear — capture with 'note <text>'")
		return nil
	}
	for _, e := range entries {
		tags := ""
		if len(e.Tags) > 0 {
			tags = " #" + strings.Join(e.Tags, " #")
		}
		fmt.Fprintf(w, " %4d  %s%s\n", e.LineNo, e.Text, tags)
	}
	fmt.Fprintln(w, "\npromote with: 'promote <line> <domain>'")
	return nil
}

func (a *App) Promote(arg string, w io.Writer) error {
	fields := strings.Fields(arg)
	if len(fields) < 2 {
		return fmt.Errorf("usage: promote <line-number> <domain>")
	}
	lineNo, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("bad line number %q", fields[0])
	}
	domain := fields[1]
	if !domainNames[domain] {
		return fmt.Errorf("domain must be hunt|math|dsa|work|research")
	}
	item, err := a.Brain.PromoteInbox(lineNo, domain)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "promoted → %s [%s/%s]\n", item.Title, domain, item.ID[:6])
	return nil
}

func (a *App) Note(text string, w io.Writer) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("empty note")
	}
	if err := a.Brain.Capture(text, a.Now()); err != nil {
		return err
	}
	fmt.Fprintln(w, "captured → inbox")
	return nil
}

func (a *App) Find(query string, w io.Writer) error {
	hits, err := a.Brain.Search(query, 12)
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		fmt.Fprintf(w, "no hits for %q\n", query)
		return nil
	}
	for _, h := range hits {
		fmt.Fprintf(w, " [%s] %s", h.Source, h.Title)
		if h.Snippet != "" && h.Snippet != h.Title {
			fmt.Fprintf(w, " — %s", h.Snippet)
		}
		fmt.Fprintf(w, " (%.0f)\n", h.Score)
	}
	return nil
}

// Index wires external markdown corpora into the search brain (read-only,
// paths + mtimes only — no content duplication).
func (a *App) Index(dirs []string, w io.Writer) error {
	if len(dirs) == 0 {
		fmt.Fprintln(w, "usage: index <dir> [dir ...]")
		return nil
	}
	n, err := a.Brain.IndexCorpus(dirs)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "indexed %d markdown files from %d dir(s) — searchable via find/remember\n", n, len(dirs))
	return nil
}

func (a *App) Remember(topic string, w io.Writer) error {
	grouped, links, err := a.Brain.Remember(topic, 15)
	if err != nil {
		return err
	}
	total := 0
	for _, g := range grouped {
		total += len(g)
	}
	if total == 0 {
		fmt.Fprintf(w, "nothing on %q yet — capture it with 'note ...'\n", topic)
		return nil
	}
	order := []string{"item:redo", "item:recall", "item:sla", "item:cadence", "item:milestone", "note", "journal", "report", "pipeline", "corpus"}
	labels := map[string]string{
		"item:redo": "REDO DRILLS", "item:recall": "RECALL CARDS", "item:sla": "ACTIONS",
		"note": "NOTES", "journal": "JOURNAL", "report": "REPORTS",
		"pipeline": "PIPELINE", "corpus": "CORPUS",
	}
	for _, src := range order {
		hits := grouped[src]
		if len(hits) == 0 {
			continue
		}
		label := labels[src]
		if label == "" {
			label = strings.ToUpper(src)
		}
		fmt.Fprintf(w, "%s\n", label)
		for _, h := range hits {
			fmt.Fprintf(w, "  • %s", h.Title)
			if h.Snippet != "" && h.Snippet != h.Title {
				fmt.Fprintf(w, " — %s", h.Snippet)
			}
			fmt.Fprintln(w)
		}
	}
	if len(links) > 0 {
		fmt.Fprintf(w, "linked: %s\n", strings.Join(links, ", "))
	}
	return nil
}

func (a *App) Help(w io.Writer) {
	fmt.Fprint(w, `jarvis commands:
  how are we doing today     daily briefing (also: status, today)
  what now                   next best action (also: next)
  review                     graded session over due recall/redo items
  cram <event>               drill items that decay before an event
  event add <name> on <date> register a date (interview, deadline)
  event list | event done    manage events
  add <type> [domain] ...    e.g. add redo dsa "LC 648" 25m
                             sla hunt due mon | milestone research by oct31
  done <title>               complete an sla/cadence/milestone
  grade <id|title> <1-4>     grade a spaced item directly
  note <text>                capture to inbox (tags inline: #math)
  inbox                      list captures
  promote <line> <domain>    turn a capture into a recall card
  find <query>               search everything
  remember <topic>           everything jarvis knows about a topic
  hunt                       application pipeline view
  sync                       pull gmail into pipeline
  sync repo                  derive items from engineering repo artifacts
  cal [file.ics]             calendar events; cal import <n> <path> [domain]
  metrics                    codeforces / github / leetcode stats
  tune [apply]               retention analysis; apply persists overrides
  optimize [domain]          fit FSRS weights (EM loop); scope to one domain
  rebalance [apply]          shift stable future dues to flatten workload
                             without crossing forgetting curves
  week                       weekly report
  stats                      local counts + retention overview
  doctor                     config + data health check
  doctor deep [--fix]        durability audit: schema/JSONL/references/
                             weights sanity; --fix quarantines + repairs
  help                       this message
  exit                       quit
`)
}
