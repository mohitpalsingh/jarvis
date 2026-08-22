package sync

import (
	"strings"
	"testing"
	"time"
)

const sampleICS = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//EN
BEGIN:VEVENT
UID:1
DTSTAMP:20260801T000000Z
DTSTART:20260824T103000Z
DTEND:20260824T113000Z
SUMMARY:Interview — Salesforce MTS\\, round 2
DESCRIPTION:with a very long description that is folded across
  multiple lines for transport
END:VEVENT
BEGIN:VEVENT
UID:2
DTSTART;VALUE=DATE:20261031
SUMMARY:Blog post deadline
END:VEVENT
END:VCALENDAR`

func TestParseICS(t *testing.T) {
	events, err := ParseICS(sampleICS)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	first := events[0]
	wantStart := time.Date(2026, 8, 24, 10, 30, 0, 0, time.UTC)
	if !first.Start.Equal(wantStart) {
		t.Errorf("start = %v, want %v", first.Start, wantStart)
	}
	if !strings.Contains(first.Summary, "Salesforce") || !strings.Contains(first.Summary, ", round 2") {
		t.Errorf("escape handling broken: %q", first.Summary)
	}
	if !strings.Contains(first.Summary, "—") {
		t.Errorf("unicode mangled: %q", first.Summary)
	}
	second := events[1]
	wantDate := time.Date(2026, 10, 31, 0, 0, 0, 0, time.Local)
	if !second.Start.Equal(wantDate) {
		t.Errorf("date-only start = %v, want %v", second.Start, wantDate)
	}
}

func TestParseICSFoldedDescription(t *testing.T) {
	events, _ := ParseICS(sampleICS)
	_ = events
	raw := "BEGIN:VEVENT\nSUMMARY:x\nDESCRIPTION:line one\n  continued here\nEND:VEVENT"
	unfolded := unfoldLines(raw)
	found := false
	for _, l := range unfolded {
		if strings.Contains(l, "line one continued here") {
			found = true
		}
	}
	if !found {
		t.Errorf("folding not handled: %v", unfolded)
	}
}

func TestParseICSBadDate(t *testing.T) {
	_, err := ParseICS("BEGIN:VEVENT\nDTSTART:not-a-date\nSUMMARY:x\nEND:VEVENT")
	if err == nil || !strings.Contains(err.Error(), "DTSTART") {
		t.Errorf("bad date must error with context: %v", err)
	}
}
