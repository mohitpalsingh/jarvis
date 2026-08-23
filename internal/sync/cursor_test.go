package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCursorPersistenceAndBackoff(t *testing.T) {
	dir := t.TempDir()
	c := NewCursorStore(dir)

	if !c.Load().LastSuccess.IsZero() {
		t.Error("fresh cursor should be zero")
	}
	if d := BackoffFor(0, time.Second); d != 0 {
		t.Errorf("backoff(0) = %v", d)
	}
	if d := BackoffFor(1, 30*time.Second); d != 30*time.Second {
		t.Errorf("backoff(1) = %v", d)
	}
	if d := BackoffFor(3, 30*time.Second); d != 2*time.Minute {
		t.Errorf("backoff(3) = %v, want 2m", d)
	}
	if d := BackoffFor(10, 30*time.Second); d != 15*time.Minute {
		t.Errorf("backoff capped = %v, want 15m", d)
	}

	c.RecordFailure()
	c.RecordFailure()
	if got := c.Load().Consecutive; got != 2 {
		t.Errorf("consecutive = %d, want 2", got)
	}
	at := time.Date(2026, 8, 23, 9, 0, 0, 0, time.UTC)
	if err := c.SaveLastSuccess(at); err != nil {
		t.Fatal(err)
	}
	reopened := NewCursorStore(dir)
	if !reopened.Load().LastSuccess.Equal(at) || reopened.Load().Consecutive != 0 {
		t.Errorf("cursor roundtrip broken: %+v", reopened.Load())
	}
	if _, err := os.Stat(filepath.Join(dir, "state", "imap-cursor.json")); err != nil {
		t.Errorf("cursor file location wrong: %v", err)
	}
}

func TestFetchSinceUsesCursorWatermarkAndPolicy(t *testing.T) {
	dir := t.TempDir()
	c := NewCursorStore(dir)

	oldSync := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	requestedFloor := oldSync.AddDate(0, 0, -30)
	c.SaveLastSuccess(oldSync)

	g := &GmailClient{
		Host: "imap.test:993", User: "u", Password: "p",
		Policy: SyncPolicy{FolderInclude: []string{"databricks"}},
		Cursor: c,
	}
	sinceUsed := time.Time{}
	g.FetchFunc = func(since time.Time) ([]EmailMessage, error) {
		sinceUsed = since
		return []EmailMessage{
			{From: "jobs@databricks.com", Subject: "screen request", Date: oldSync.Add(time.Hour)},
			{From: "friend@gmail.com", Subject: "lunch?", Date: oldSync.Add(time.Hour)},
		}, nil
	}

	msgs, err := g.FetchSince(requestedFloor)
	if err != nil {
		t.Fatal(err)
	}
	if !sinceUsed.Equal(oldSync) {
		t.Errorf("since = %v, want persisted watermark %v (not the older floor)", sinceUsed, oldSync)
	}
	if len(msgs) != 1 || !strings.Contains(msgs[0].From, "databricks") {
		t.Errorf("policy filter failed: %+v", msgs)
	}
	if c.Load().Consecutive != 0 {
		t.Error("success must reset failure count")
	}
}

func TestFetchSinceRecordsBackoffOnFailure(t *testing.T) {
	dir := t.TempDir()
	c := NewCursorStore(dir)
	g := &GmailClient{Host: "x", User: "u", Password: "p", Cursor: c}
	g.FetchFunc = func(time.Time) ([]EmailMessage, error) {
		return nil, os.ErrPermission
	}
	if _, err := g.FetchSince(time.Now()); err == nil {
		t.Fatal("expected error")
	}
	if c.Load().Consecutive != 1 {
		t.Errorf("failure not recorded: %+v", c.Load())
	}
}

func TestLabelHelpers(t *testing.T) {
	m := EmailMessage{Labels: []string{"jarvis-hunt", "Important"}}
	if !m.HasLabel("JARVIS-HUNT") {
		t.Error("label match should be case-insensitive")
	}
	if m.HasLabel("nope") {
		t.Error("false positive label")
	}
	m2 := EmailMessage{}
	if m2.MatchesPolicy(SyncPolicy{}) != true {
		t.Error("empty policy allows all")
	}
}
