package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func TestDebriefGeneratesWeaknessDrills(t *testing.T) {
	a := newTestApp(t)
	var buf strings.Builder
	if err := a.DebriefAdd("Salesforce", "DSA round", 2, []string{"sliding window variants", "trie optimization"}, "ran out of time", &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "debrief logged") || !strings.Contains(out, "2 weakness drill") {
		t.Fatalf("add output: %s", out)
	}
	items := a.Store.FindByTitle("Drill: sliding window")
	if len(items) == 0 {
		t.Fatal("weakness drill not generated")
	}
	drill := items[0]
	if drill.Type != engine.TypeRedo || !strings.Contains(drill.Body, "Salesforce DSA round") {
		t.Errorf("drill content wrong: %+v", drill)
	}
	foundTag := false
	for _, tg := range drill.Tags {
		if tg == "debrief" || tg == "salesforce" {
			foundTag = true
		}
	}
	if !foundTag {
		t.Errorf("tags missing: %v", drill.Tags)
	}
}

func TestDebriefListFlagsRepeatedWeaknesses(t *testing.T) {
	a := newTestApp(t)
	var buf strings.Builder
	a.DebriefAdd("Amazon", "DSA-1", 2, []string{"dp on trees"}, "", &buf)
	a.DebriefAdd("Google", "DSA-1", 3, []string{"DP on Trees", "matrix tricks"}, "", &buf)

	buf.Reset()
	if err := a.DebriefList(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "DEBRIEFS (2)") {
		t.Errorf("list header/count wrong:\n%s", out)
	}
	if !strings.Contains(out, "REPEATED WEAKNESSES") || !strings.Contains(strings.ToLower(out), "dp on trees") {
		t.Errorf("repeated weakness not surfaced:\n%s", out)
	}
}

func TestDebriefFromArgsParsing(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.DebriefFromArgs(`Metaforms pairing round 4 missed: golang concurrency; sql indexes`, &buf); err != nil {
		t.Fatal(err)
	}
	debriefs, _ := a.loadDebriefs()
	if len(debriefs) != 1 {
		t.Fatalf("debriefs = %d", len(debriefs))
	}
	d := debriefs[0]
	if d.Company != "Metaforms" || d.SelfGrade != 4 {
		t.Errorf("parsed wrong: %+v", d)
	}
	if len(d.Missed) != 2 {
		t.Errorf("missed = %v", d.Missed)
	}
	if !strings.Contains(d.Round, "pairing") {
		t.Errorf("round = %q", d.Round)
	}
}

func gradeField() int { return 4 }
