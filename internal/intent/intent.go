package intent

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/mohitpalsingh/jarvis/internal/app"
)

type Result int

const (
	Handled Result = iota
	Exit
	NotFound
)

type Router struct {
	App *app.App
}

func (r *Router) Route(input string, w io.Writer, stdin *bufio.Reader) Result {
	line := strings.TrimSpace(input)
	if line == "" {
		return Handled
	}
	lower := strings.ToLower(line)
	a := r.App

	switch {
	case lower == "exit" || lower == "quit" || lower == ":q" || lower == "q":
		fmt.Fprintln(w, "o7 — see you tomorrow")
		return Exit
	case lower == "help" || lower == "?" || lower == "h":
		a.Help(w)
	case matches(lower, "how are we doing", "howre we doing", "how are things", "status", "briefing", "today", "how did we do", "whats the status", "whats up"):
		a.Briefing(w)
	case matches(lower, "day", "my day", "full day"):
		a.Day(w)
	case matches(lower, "what now", "next", "whats next", "what should i do"):
		a.WhatNow(w)
	case hasPrefix(lower, "review", "drill", "grind"):
		if err := a.Review(w, stdin); err != nil {
			fmt.Fprintf(w, "review: %v\n", err)
		}
	case hasPrefix(lower, "add", "new"):
		if err := a.Add(strings.TrimSpace(stripFirst(line)), w); err != nil {
			fmt.Fprintf(w, "add: %v\n", err)
		}
	case hasPrefix(lower, "done", "complete", "finished", "did"):
		if err := a.Done(stripVerb(stripFirst(line)), w); err != nil {
			fmt.Fprintf(w, "done: %v\n", err)
		}
	case hasPrefix(lower, "grade"):
		fields := strings.Fields(stripFirst(line))
		if len(fields) < 2 {
			fmt.Fprintln(w, "usage: grade <id|title words> <1-4|good|hard|fail>")
		} else if err := a.Grade(strings.Join(fields[:len(fields)-1], " "), fields[len(fields)-1], w); err != nil {
			fmt.Fprintf(w, "grade: %v\n", err)
		}
	case hasPrefix(lower, "note", "capture", "remember that") && !hasPrefix(lower, "notebook"):
		text := stripFirst(line)
		if hasPrefix(lower, "remember that") {
			text = stripCaseInsensitivePrefix(line, "remember that")
		}
		if err := a.Note(text, w); err != nil {
			fmt.Fprintf(w, "note: %v\n", err)
		}
	case hasPrefix(lower, "inbox") && !strings.Contains(lower, "promote"):
		if err := a.Inbox(w); err != nil {
			fmt.Fprintf(w, "inbox: %v\n", err)
		}
	case hasPrefix(lower, "promote"):
		if err := a.Promote(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "promote: %v\n", err)
		}
	case hasPrefix(lower, "find", "search"):
		if err := a.Find(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "find: %v\n", err)
		}
	case hasPrefix(lower, "index"):
		dirs := strings.Fields(stripFirst(line))
		if err := a.Index(dirs, w); err != nil {
			fmt.Fprintf(w, "index: %v\n", err)
		}
	case hasPrefix(lower, "ask"):
		if err := a.Ask(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "ask: %v\n", err)
		}
	case hasPrefix(lower, "remember"):
		if err := a.Remember(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "remember: %v\n", err)
		}
	case hasPrefix(lower, "hunt") && (strings.Contains(lower, "analytic") || strings.Contains(lower, "roi")):
		if err := a.FunnelAnalytics(w); err != nil {
			fmt.Fprintf(w, "funnel: %v\n", err)
		}
	case matches(lower, "funnel", "analytics"):
		if err := a.FunnelAnalytics(w); err != nil {
			fmt.Fprintf(w, "funnel: %v\n", err)
		}
	case matches(lower, "hunt", "pipeline", "applications", "jobs"):
		a.Hunt(w)
	case matches(lower, "sync", "check mail", "pull mail", "sync mail"):
		if strings.Contains(lower, "repo") {
			if err := a.SyncRepo(w); err != nil {
				fmt.Fprintf(w, "sync repo: %v\n", err)
			}
		} else if err := a.Sync(w); err != nil {
			fmt.Fprintf(w, "sync: %v\n", err)
		}
	case hasPrefix(lower, "event"):
		sub := stripFirst(line)
		switch {
		case sub == "" || strings.HasPrefix(strings.ToLower(sub), "list"):
			if err := a.EventList(w); err != nil {
				fmt.Fprintf(w, "event: %v\n", err)
			}
		case hasPrefix(lower, "event add"):
			if err := a.EventAdd(stripFirst(stripFirst(line)), w); err != nil {
				fmt.Fprintf(w, "event: %v\n", err)
			}
		case hasPrefix(lower, "event done") || hasPrefix(lower, "event close"):
			if err := a.EventDone(stripFirst(stripFirst(line)), w); err != nil {
				fmt.Fprintf(w, "event: %v\n", err)
			}
		default:
			fmt.Fprintln(w, "usage: event [add <name> on <date> | list | done <name>]")
		}
	case hasPrefix(lower, "cram"):
		topic := stripFirst(line)
		if topic == "" {
			if err := a.EventList(w); err != nil {
				fmt.Fprintf(w, "cram: %v\n", err)
			}
		} else if err := a.Cram(topic, w, func() (string, bool) {
			cramLine, cramErr := stdin.ReadString('\n')
			if cramErr != nil && cramLine == "" {
				return "", false
			}
			return strings.TrimSpace(cramLine), true
		}); err != nil {
			fmt.Fprintf(w, "cram: %v\n", err)
		}
	case matches(lower, "week", "weekly", "report", "weekly report"):
		a.Week(w)
	case matches(lower, "stats", "progress"):
		a.Stats(w)
	case hasPrefix(lower, "abreport") || lower == "a/b":
		if err := a.ABReport(w); err != nil {
			fmt.Fprintf(w, "ab: %v\n", err)
		}
	case matches(lower, "scoreboard", "score"):
		if err := a.Scoreboard(w); err != nil {
			fmt.Fprintf(w, "scoreboard: %v\n", err)
		}
	case matches(lower, "metrics"):
		if err := a.Metrics(w); err != nil {
			fmt.Fprintf(w, "metrics: %v\n", err)
		}
	case hasPrefix(lower, "offer add"):
		if err := a.OfferAdd(stripFirst(stripFirst(line)), w); err != nil {
			fmt.Fprintf(w, "offer: %v\n", err)
		}
	case hasPrefix(lower, "offers") || lower == "offer":
		if err := a.OffersCompare(w); err != nil {
			fmt.Fprintf(w, "offers: %v\n", err)
		}
	case hasPrefix(lower, "debrief"):
		if err := a.DebriefFromArgs(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "debrief: %v\n", err)
		}
	case hasPrefix(lower, "sprint"):
		switch {
		case hasPrefix(lower, "sprint start"):
			if err := a.SprintStart(stripFirst(stripFirst(line)), w); err != nil {
				fmt.Fprintf(w, "sprint: %v\n", err)
			}
		case hasPrefix(lower, "sprint stop") || hasPrefix(lower, "sprint off"):
			if err := a.SprintStop(w); err != nil {
				fmt.Fprintf(w, "sprint: %v\n", err)
			}
		default:
			a.SprintStatus(w)
		}
	case matches(lower, "doctor", "checkup"):
		deep, fix := false, false
		for _, f := range strings.Fields(lower)[1:] {
			switch f {
			case "deep", "--deep":
				deep = true
			case "fix", "--fix":
				fix = true
			}
		}
		if deep || fix {
			a.DoctorDeep(w, fix)
		} else {
			a.Doctor(w)
		}
	case hasPrefix(lower, "optimize"):
		fields := strings.Fields(lower)
		domain := ""
		if len(fields) > 1 {
			domain = fields[1]
		}
		if err := a.Optimize(w, domain); err != nil {
			fmt.Fprintf(w, "optimize: %v\n", err)
		}
		if hasPrefix(lower, "optimize full") || strings.Contains(lower, "--full") {
			fmt.Fprintln(w, "\n── phase 2: retention tuning ──")
			if err := a.Tune(true, w); err != nil {
				fmt.Fprintf(w, "tune: %v\n", err)
			}
		}
	case hasPrefix(lower, "anki"):
		fields := strings.Fields(stripFirst(line))
		domain, path := "dsa", ""
		for i := 0; i < len(fields); i++ {
			if fields[i] == "--domain" && i+1 < len(fields) {
				domain = fields[i+1]
				i++
			} else if path == "" {
				path = fields[i]
			}
		}
		if err := a.AnkiImport(path, domain, 500, w); err != nil {
			fmt.Fprintf(w, "anki: %v\n", err)
		}
	case hasPrefix(lower, "export"):
		fields := strings.Fields(stripFirst(line))
		dest, recipient := "", ""
		for i := 0; i < len(fields); i++ {
			if fields[i] == "--age" && i+1 < len(fields) {
				recipient = fields[i+1]
				i++
			} else if dest == "" {
				dest = fields[i]
			}
		}
		if err := a.Export(dest, recipient, w); err != nil {
			fmt.Fprintf(w, "export: %v\n", err)
		}
	case hasPrefix(lower, "import"):
		fields := strings.Fields(stripFirst(line))
		archive, identity := "", ""
		for i := 0; i < len(fields); i++ {
			if fields[i] == "--identity" && i+1 < len(fields) {
				identity = fields[i+1]
				i++
			} else if archive == "" {
				archive = fields[i]
			}
		}
		if err := a.ImportDecrypt(archive, identity, w); err != nil {
			fmt.Fprintf(w, "import: %v\n", err)
		}
	case hasPrefix(lower, "tune"):
		fields := strings.Fields(lower)
		apply := len(fields) > 1 && fields[1] == "apply"
		if err := a.Tune(apply, w); err != nil {
			fmt.Fprintf(w, "tune: %v\n", err)
		}
	case hasPrefix(lower, "rebalance"):
		if err := a.Rebalance(w, strings.Contains(lower, "apply")); err != nil {
			fmt.Fprintf(w, "rebalance: %v\n", err)
		}
	case hasPrefix(lower, "cal import") || hasPrefix(lower, "calendar import"):
		if err := a.CalImport(stripFirst(stripFirst(line)), w); err != nil {
			fmt.Fprintf(w, "cal: %v\n", err)
		}
	case hasPrefix(lower, "cal", "calendar"):
		if _, err := a.Cal(stripFirst(line), w); err != nil {
			fmt.Fprintf(w, "cal: %v\n", err)
		}
	case strings.HasPrefix(lower, "n ") && len(line) > 2 && !strings.HasPrefix(lower, "note"):
		if err := a.Note(line[2:], w); err != nil {
			fmt.Fprintf(w, "note: %v\n", err)
		}
	default:
		return NotFound
	}
	return Handled
}

func (r *Router) NotFoundHelp(input string, w io.Writer) {
	lower := strings.ToLower(strings.TrimSpace(input))
	if strings.HasSuffix(lower, "?") {
		topic := strings.TrimSuffix(lower, "?")
		topic = strings.TrimSpace(strings.TrimPrefix(topic, strings.Join(strings.Fields(topic)[:1], " ")))
		if topic == "" {
			topic = strings.TrimSuffix(lower, "?")
		}
		if err := r.App.Remember(strings.TrimPrefix(topic, "what is "), w); err != nil {
			fmt.Fprintf(w, "remember: %v\n", err)
		}
		return
	}
	fmt.Fprintf(w, "not sure what you mean by %q — try 'help', or 'remember %s'\n", input, input)
}

func stripCaseInsensitivePrefix(line, prefix string) string {
	if len(line) >= len(prefix) && strings.EqualFold(line[:len(prefix)], prefix) {
		return strings.TrimSpace(line[len(prefix):])
	}
	return strings.TrimSpace(line)
}

func readLine(r *bufio.Reader) string {
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

func matches(lower string, options ...string) bool {
	for _, opt := range options {
		if lower == opt || strings.HasPrefix(lower, opt+" ") || strings.HasPrefix(lower, opt+"?") {
			return true
		}
	}
	return false
}

func hasPrefix(lower string, options ...string) bool {
	for _, opt := range options {
		if strings.HasPrefix(lower, opt+" ") || lower == opt {
			return true
		}
	}
	return false
}

func stripFirst(line string) string {
	fields := strings.Fields(line)
	if len(fields) <= 1 {
		return ""
	}
	return strings.TrimSpace(line[len(fields[0]):])
}

func stripVerb(phrase string) string {
	phrase = strings.TrimSpace(phrase)
	for _, v := range []string{"i ", "we ", "my ", "the ", "a ", "an ", "it ", "was ", "is "} {
		phrase = strings.TrimPrefix(phrase, v)
	}
	return strings.TrimSpace(phrase)
}
