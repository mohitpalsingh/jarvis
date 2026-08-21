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
}

func (g *GmailClient) Configured() bool {
	return g.User != "" && g.Password != ""
}

func (g *GmailClient) FetchSince(since time.Time) ([]EmailMessage, error) {
	if !g.Configured() {
		return nil, ErrNotConfigured
	}
	msgs, err := g.fetchIMAP(since)
	if err != nil {
		return nil, fmt.Errorf("gmail imap: %w", err)
	}
	return msgs, nil
}
