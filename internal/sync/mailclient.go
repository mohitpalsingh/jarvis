package sync

import (
	"errors"
	"fmt"
	"time"
)

var ErrNotConfigured = errors.New("sync source not configured")

type MailClient interface {
	FetchSince(since time.Time) ([]EmailMessage, error)
}

type GmailClient struct {
	Host     string
	User     string
	Password string
	Folder   string
	Policy   SyncPolicy
	Cursor   *CursorStore

	// FetchFunc overrides the IMAP transport (test seam; nil = real IMAP).
	FetchFunc func(since time.Time) ([]EmailMessage, error)
}

func (g *GmailClient) Configured() bool {
	return g.User != "" && g.Password != ""
}

// FetchSince applies the hardening pipeline around the raw IMAP fetch:
// cursor-based since (never older than the requested floor), From allowlist,
// and backoff accounting on failures.
func (g *GmailClient) FetchSince(since time.Time) ([]EmailMessage, error) {
	if !g.Configured() {
		return nil, ErrNotConfigured
	}
	if g.Cursor != nil {
		if last := g.Cursor.Load().LastSuccess; last.After(since) {
			since = last
		}
	}
	fetch := g.fetchIMAP
	if g.FetchFunc != nil {
		fetch = g.FetchFunc
	}
	msgs, err := fetch(since)
	if err != nil {
		if g.Cursor != nil {
			g.Cursor.RecordFailure()
		}
		return nil, fmt.Errorf("gmail imap: %w", err)
	}
	filtered := msgs[:0]
	for _, m := range msgs {
		if m.MatchesPolicy(g.Policy) {
			filtered = append(filtered, m)
		}
	}
	if g.Cursor != nil {
		watermark := time.Now()
		if len(msgs) > 0 {
			for _, m := range msgs {
				if m.Date.After(watermark) {
					watermark = m.Date
				}
			}
			watermark = watermark.Add(-time.Minute)
		} else {
			watermark = since
		}
		_ = g.Cursor.SaveLastSuccess(watermark)
	}
	return filtered, nil
}
