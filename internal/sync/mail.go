package sync

import (
	"fmt"
	"strings"
	"time"
)

type EmailMessage struct {
	From    string
	Subject string
	Date    time.Time
	Labels  []string
}

// MatchesPolicy reports whether the message passes the From allowlist.
func (m EmailMessage) MatchesPolicy(policy SyncPolicy) bool {
	if len(policy.FolderInclude) == 0 {
		return true
	}
	from := strings.ToLower(m.From)
	for _, want := range policy.FolderInclude {
		if strings.Contains(from, strings.ToLower(want)) {
			return true
		}
	}
	return false
}

// HasLabel reports Gmail-label membership (X-GM-LABELS surface as IMAP flags).
func (m EmailMessage) HasLabel(label string) bool {
	for _, l := range m.Labels {
		if strings.EqualFold(l, label) {
			return true
		}
	}
	return false
}

type Classification struct {
	Kind     string
	Company  string
	RoleHint string
}

var atsProviders = []string{
	"greenhouse.io", "workday", "myworkdayjobs", "smartrecruiters",
	"lever.co", "icims.com", "ashbyhq.com", "jobvite.com", "successfactors",
	"taleo.net", "eightfold.ai", "gem.com", "rippling.com",
}

var freeMail = map[string]bool{
	"gmail.com": true, "outlook.com": true, "yahoo.com": true,
	"hotmail.com": true, "proton.me": true, "icloud.com": true,
}

var rejectPhrases = []string{
	"not moving forward", "decided not to proceed", "unable to move forward",
	"will not be moving forward", "chosen not to progress", "regret to inform",
	"not be proceeding with your application", "decided to move forward with other candidates",
}

var interviewPhrases = []string{
	"interview", "screening call", "schedule a call", "scheduling a call", "schedule time",
	"hiring manager", "would love to chat", "would like to chat", "availability for a call",
	"shortlisted", "would like to schedule", "can we set up",
}

var offerPhrases = []string{"offer", "compensation package", "congratulations on your offer"}

var ackPhrases = []string{
	"application received", "thank you for applying", "thanks for applying",
	"we received your application", "your application has been",
}

func Classify(msg EmailMessage) Classification {
	c := Classification{Kind: "other"}
	c.Company = companyFrom(msg.From, msg.Subject)
	lower := strings.ToLower(msg.Subject)

	for _, p := range rejectPhrases {
		if strings.Contains(lower, p) {
			c.Kind = "ats_reject"
			return c
		}
	}
	for _, p := range ackPhrases {
		if strings.Contains(lower, p) {
			c.Kind = "application_ack"
			return c
		}
	}
	for _, p := range offerPhrases {
		if strings.Contains(lower, p) {
			c.Kind = "offer"
			return c
		}
	}
	for _, p := range interviewPhrases {
		if strings.Contains(lower, p) {
			c.Kind = "interview_invite"
			c.RoleHint = msg.Subject
			return c
		}
	}
	return c
}

var rolePrefixes = map[string]bool{
	"noreply": true, "no-reply": true, "notifications": true,
	"jobs": true, "careers": true, "recruiting": true, "talent": true,
	"hr": true, "hiring": true, "team": true, "mail": true, "email": true,
	"info": true, "support": true, "hello": true,
}

func companyFrom(from, subject string) string {
	from = strings.TrimSpace(from)
	if i := strings.Index(from, "<"); i >= 0 && strings.HasSuffix(from, ">") {
		from = from[i+1 : len(from)-1]
	}
	at := strings.LastIndex(from, "@")
	if at < 0 {
		return fallbackCompany(subject)
	}
	domain := strings.ToLower(from[at+1:])
	domain = strings.TrimSuffix(domain, ".")
	parts := strings.Split(domain, ".")
	base := parts[0]
	for _, provider := range atsProviders {
		if strings.Contains(domain, provider) {
			return fallbackCompany(subject)
		}
	}
	if freeMail[domain] || rolePrefixes[base] {
		return fallbackCompany(subject)
	}
	if strings.Contains(base, "no-reply") || strings.Contains(base, "noreply") {
		return fallbackCompany(subject)
	}
	return titleCase(base)
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func fallbackCompany(subject string) string {
	words := strings.Fields(subject)
	for _, w := range words {
		w = strings.Trim(w, ",:!?()[]\"'")
		if len(w) > 2 && w[0] >= 'A' && w[0] <= 'Z' && !isCommonWord(w) {
			return w
		}
	}
	return "unknown"
}

func isCommonWord(w string) bool {
	switch strings.ToLower(w) {
	case "your", "application", "update", "interview", "next", "steps", "the", "for", "regarding", "thanks", "thank", "we", "received", "invitation", "re", "fwd", "opportunity", "position", "role", "team", "company", "congratulations", "offer", "please", "action", "required", "confirm", "welcome", "moving", "forward", "status":
		return true
	}
	return false
}

func (c Classification) Summary() string {
	switch c.Kind {
	case "ats_reject":
		return fmt.Sprintf("ATS rejection — %s", c.Company)
	case "interview_invite":
		return fmt.Sprintf("Human reply — %s", c.Company)
	case "offer":
		return fmt.Sprintf("OFFER — %s", c.Company)
	case "application_ack":
		return fmt.Sprintf("Application ack — %s", c.Company)
	}
	return fmt.Sprintf("Email — %s", c.Company)
}
