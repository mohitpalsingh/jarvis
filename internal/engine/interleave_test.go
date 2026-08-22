package engine

import (
	"testing"
	"time"
)

func TestInterleaveAlternatesDomains(t *testing.T) {
	now := time.Now()
	mk := func(domain string) QueueEntry {
		return QueueEntry{Item: &Item{ID: NewID(), Domain: domain, Type: TypeRecall, EstMinutes: 10, CreatedAt: now}}
	}
	in := []QueueEntry{mk("math"), mk("math"), mk("math"), mk("dsa"), mk("dsa"), mk("research")}
	out := Interleave(in)
	if len(out) != len(in) {
		t.Fatalf("length changed: %d → %d", len(in), len(out))
	}
	sameRun := 0
	maxRun := 0
	prev := ""
	for _, e := range out {
		if e.Item.Domain == prev {
			sameRun++
			if sameRun > maxRun {
				maxRun = sameRun
			}
		} else {
			sameRun = 0
		}
		prev = e.Item.Domain
	}
	if maxRun > 1 {
		t.Errorf("domain run of %d — interleaving broken: %v", maxRun+1, domainsOf(out))
	}
}

func TestInterleaveSmallQueuesUntouched(t *testing.T) {
	now := time.Now()
	in := []QueueEntry{{Item: &Item{ID: "a", Domain: "math", CreatedAt: now}}, {Item: &Item{ID: "b", Domain: "dsa", CreatedAt: now}}}
	if got := Interleave(in); len(got) != 2 {
		t.Errorf("small queue altered: %d", len(got))
	}
	if Interleave(nil) != nil {
		t.Error("nil should stay nil")
	}
}

func TestInterleavePreservesWithinDomainRiskOrder(t *testing.T) {
	now := time.Now()
	a := QueueEntry{Item: &Item{ID: "early", Domain: "math", CreatedAt: now}}
	b := QueueEntry{Item: &Item{ID: "late", Domain: "math", CreatedAt: now}}
	out := Interleave([]QueueEntry{mkOther(), a, b})
	foundEarly := -1
	foundLate := -1
	for i, e := range out {
		if e.Item.ID == "early" {
			foundEarly = i
		}
		if e.Item.ID == "late" {
			foundLate = i
		}
	}
	if foundEarly > foundLate || foundEarly < 0 {
		t.Errorf("within-domain order violated: early=%d late=%d (%v)", foundEarly, foundLate, domainsOf(out))
	}
}

func mkOther() QueueEntry {
	return QueueEntry{Item: &Item{ID: NewID(), Domain: "dsa", CreatedAt: time.Now()}}
}

func domainsOf(es []QueueEntry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Item.Domain)
	}
	return out
}
