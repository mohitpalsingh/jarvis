package sync

import (
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// fetchIMAP connects, selects the configured folder (default INBOX), searches
// SINCE the watermark and returns messages with their Gmail labels attached.
func (g *GmailClient) fetchIMAP(since time.Time) ([]EmailMessage, error) {
	conn, err := imapclient.DialTLS(g.Host, nil)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := conn.Login(g.User, g.Password).Wait(); err != nil {
		return nil, err
	}
	folder := g.Folder
	if folder == "" {
		folder = "INBOX"
	}
	if _, err := conn.Select(folder, nil).Wait(); err != nil {
		return nil, err
	}

	searchData, err := conn.Search(&imap.SearchCriteria{Since: since}, nil).Wait()
	if err != nil {
		return nil, err
	}
	if searchData == nil || searchData.Count == 0 {
		return nil, nil
	}

	messages, err := conn.Fetch(searchData.All, &imap.FetchOptions{
		Envelope: true,
		Flags:    true,
	}).Collect()
	if err != nil {
		return nil, err
	}

	var out []EmailMessage
	for _, msg := range messages {
		env := msg.Envelope
		if env == nil {
			continue
		}
		m := EmailMessage{Date: env.Date, Subject: strings.TrimSpace(env.Subject)}
		for _, addr := range env.From {
			if addr.Mailbox != "" && addr.Host != "" {
				m.From = addr.Mailbox + "@" + addr.Host
				break
			}
		}
		for _, f := range msg.Flags {
			flag := string(f)
			if strings.HasPrefix(flag, "\\") {
				continue
			}
			m.Labels = append(m.Labels, flag)
		}
		if m.From != "" && m.Subject != "" {
			out = append(out, m)
		}
	}
	return out, nil
}
