package seed

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func Run(a *app.App, force bool, packName string, w io.Writer) error {
	if !force && len(a.Store.All()) > 0 {
		fmt.Fprintf(w, "data dir already has %d items; use --force to add seeds anyway\n", len(a.Store.All()))
		return nil
	}
	pack, ok := PackByName(packName)
	if !ok {
		return fmt.Errorf("unknown pack %q (available: personal, faang-dsa, systems)", packName)
	}
	now := a.Now()
	year, month, day := now.Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, now.Location())

	nextDow := func(target time.Weekday, hour, min int) time.Time {
		offset := int(target - today.Weekday())
		if offset <= 0 {
			offset += 7
		}
		return today.AddDate(0, 0, offset).Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
	}

	var specs []spec
	switch pack.Name {
	case "personal":
		specs = personalSpecs(now, nextDow)
	case "faang-dsa":
		specs = faangDsaSpecs(now)
	case "systems":
		specs = systemsSpecs(now)
	}

	for _, sp := range specs {
		item := a.Sched.NewItem(sp.typ, sp.domain, sp.title, sp.body, sp.est, now)
		item.Tags = append(item.Tags, sp.tags...)
		if sp.apply != nil {
			sp.apply(item)
		}
		if err := a.Store.Save(item); err != nil {
			return fmt.Errorf("seed %q: %w", sp.title, err)
		}
		fmt.Fprintf(w, "seeded %-10s %-9s %s\n", sp.domain, sp.typ, strings.Join(strings.Fields(sp.title)[:minWords(sp.title, 6)], " "))
	}
	fmt.Fprintf(w, "\n%d items seeded from pack %q. Open jarvis and say 'how are we doing today'\n", len(specs), pack.Name)
	return nil
}	// Pack is a named seed collection. "personal" preserves the original
// Mohit-specific pipeline; the rest are generic goal packs for OSS users.
type Pack struct {
	Name        string
	Description string
	Build       func(now time.Time) []spec
}

var Packs = []Pack{
	{Name: "personal", Description: "Mohit's live pipeline (default)"},
	{Name: "faang-dsa", Description: "tries/DP/graph re-solve drills + interview sprint"},
	{Name: "systems", Description: "HLD/LLD mastery reps and design-writing cadence"},
}

func PackByName(name string) (Pack, bool) {
	for _, p := range Packs {
		if p.Name == name {
			return p, true
		}
	}
	return Pack{}, false
}

type spec struct {
	typ    engine.ItemType
	domain string
	title  string
	body   string
	est    int
	tags   []string
	apply  func(*engine.Item)
}

func personalSpecs(now time.Time, nextDow func(time.Weekday, int, int) time.Time) []spec {
	return []spec{
		{
			typ: engine.TypeSLA, domain: "hunt",
			title: "Salesforce callback — Riya (MTS base >= 28 LPA)",
			body:  "Expect callback Monday. Get FULL comp breakdown before judging: base/bonus/RSU split. Level calibration win per rejection-analysis H3.",
			est:   15,
			apply: func(i *engine.Item) { d := nextDow(time.Monday, 18, 0); i.SLADue = &d },
		},
		{
			typ: engine.TypeSLA, domain: "hunt",
			title: "Metaforms takehome submission",
			body:  "Senior Product Engineer takehome. Onsite ~week 2 of Sept if passed. Steer toward agent-harness/eval scope per jeff-dean-path Path B.",
			est:   120,
			apply: func(i *engine.Item) { d := nextDow(time.Friday, 18, 0); i.SLADue = &d },
		},
		{
			typ: engine.TypeCadence, domain: "hunt",
			title: "Referral outreach — new connections",
			body:  "5 connections/week at target companies. Google referral well is dry — only NEW referrers in comms/messaging/real-time infra teams.",
			est:   45, tags: []string{"referral"},
			apply: func(i *engine.Item) { i.PeriodDays = 7 },
		},
		{
			typ: engine.TypeMilestone, domain: "research",
			title: "First blog post — Building Attention From Scratch",
			body:  "Q1 required deliverable per jeff-dean-path calibration. Writing muscle proven; venue missing. Repo + post skeleton.",
			est:   240,
			apply: func(i *engine.Item) {
				target := time.Date(now.Year(), time.October, 31, 23, 59, 0, 0, now.Location())
				i.TargetDate = &target
			},
		},
		{
			typ: engine.TypeCadence, domain: "research",
			title: "Weekly floor — Sunday build+write block",
			body:  "Non-negotiable 2h: 1h build progress OR study, 1h writing. The antidote to the empty-problem-logs failure mode.",
			est:   120, tags: []string{"floor"},
			apply: func(i *engine.Item) { i.PeriodDays = 7 },
		},
		{
			typ: engine.TypeRecall, domain: "math",
			title: "Why divide attention scores by sqrt(d_k)?",
			body:  "Variance argument: dot products grow linearly with d_k; softmax saturates without scaling.",
			est:   10,
		},
		{
			typ: engine.TypeRecall, domain: "math",
			title: "Cross-entropy + softmax gradient shortcut",
			body:  "dL/dz = p - y. Derive it once, remember the shortcut forever.",
			est:   10,
		},
		{
			typ: engine.TypeRedo, domain: "math",
			title: "Derive scaled dot-product attention by hand",
			body:  "Blank page: QKV shapes, masking, softmax rows, output projection. Then vectorize mentally.",
			est:   30,
		},
		{
			typ: engine.TypeRedo, domain: "dsa",
			title: "LC 208 Implement Trie from blank file",
			body:  "Insert/search/prefix. Timed. Edge: empty string, single char words.",
			est:   25,
		},
		{
			typ: engine.TypeRedo, domain: "dsa",
			title: "LC 421 Maximum XOR pair via trie",
			body:  "Bit-by-bit greedy over trie. Tries gap target: 8 total.",
			est:   30,
		},
		{
			typ: engine.TypeRedo, domain: "dsa",
			title: "Graph BFS template from blank file",
			body:  "Adjacency build, queue, visited-on-enqueue, level tracking. Graphs gap: target 50.",
			est:   20,
		},
		{
			typ: engine.TypeMilestone, domain: "work",
			title: "Stability initiative — execution checkpoint",
			body:  "Leadership sponsorship done Aug 21. Execution planned this quarter; firefighting 45%→11% story needs continued receipts.",
			est:   60,
			apply: func(i *engine.Item) {
				target := time.Date(now.Year(), time.September, 15, 23, 59, 0, 0, now.Location())
				i.TargetDate = &target
			},
		},
	}
}

func minWords(s string, n int) int {
	fields := strings.Fields(s)
	if len(fields) < n {
		return len(fields)
	}
	return n
}
