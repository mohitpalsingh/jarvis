package sync

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Application struct {
	Company    string     `json:"company"`
	Role       string     `json:"role,omitempty"`
	Status     string     `json:"status"`
	Applied    *time.Time `json:"applied,omitempty"`
	LastSignal *time.Time `json:"last_signal,omitempty"`
}

const (
	StatusApplied   = "applied"
	StatusAck       = "ack"
	StatusRejected  = "rejected"
	StatusInterview = "interview"
	StatusOffer     = "offer"
	StatusSilent    = "silent"
)

type Pipeline struct {
	mu   sync.Mutex
	path string
}

func NewPipeline(dataDir string) *Pipeline {
	return &Pipeline{path: dataDir + "/pipeline/applications.md"}
}

func (p *Pipeline) Load() ([]Application, error) {
	raw, err := os.ReadFile(p.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var apps []Application
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "| ") || strings.Contains(line, "---") || strings.HasPrefix(line, "| Company") {
			continue
		}
		cols := splitRow(line)
		if len(cols) < 5 {
			continue
		}
		app := Application{
			Company: strings.TrimSpace(cols[0]),
			Role:    strings.TrimSpace(cols[1]),
			Status:  strings.TrimSpace(cols[2]),
		}
		if t := parseDate(cols[3]); t != nil {
			app.Applied = t
		}
		if t := parseDate(cols[4]); t != nil {
			app.LastSignal = t
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func (p *Pipeline) Save(apps []Application) error {
	sort.Slice(apps, func(i, j int) bool { return apps[i].Company < apps[j].Company })
	var b strings.Builder
	b.WriteString("# Application Pipeline\n\n")
	b.WriteString("Maintained by jarvis hunt-sync. Hand-editable.\n\n")
	b.WriteString("| Company | Role | Status | Applied | Last Signal |\n")
	b.WriteString("|---------|------|--------|---------|-------------|\n")
	for _, a := range apps {
		applied := "-"
		last := "-"
		if a.Applied != nil {
			applied = a.Applied.Format("2006-01-02")
		}
		if a.LastSignal != nil {
			last = a.LastSignal.Format("2006-01-02")
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			escapeCell(a.Company), escapeCell(a.Role), escapeCell(a.Status), applied, last)
	}
	if err := os.MkdirAll(dirOfPath(p.path), 0o755); err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}

func (p *Pipeline) Apply(kind, company, role string, when time.Time) ([]Application, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	apps, err := p.Load()
	if err != nil {
		return nil, false, err
	}
	idx := -1
	for i := range apps {
		if strings.EqualFold(apps[i].Company, company) {
			idx = i
			break
		}
	}
	changed := false
	newStatus := ""
	switch kind {
	case "application_ack":
		newStatus = StatusAck
	case "ats_reject":
		newStatus = StatusRejected
	case "human_reply", "interview_invite":
		newStatus = StatusInterview
	case "offer":
		newStatus = StatusOffer
	default:
		return apps, false, nil
	}
	if idx < 0 {
		app := Application{Company: company, Role: role, Status: newStatus, LastSignal: &when}
		if kind == "application_ack" || newStatus == StatusInterview {
			t := when
			app.Applied = &t
		}
		apps = append(apps, app)
		changed = true
	} else if rank(newStatus) > rank(apps[idx].Status) || !sameDayPtr(apps[idx].LastSignal, when) {
		apps[idx].LastSignal = &when
		if rank(newStatus) > rank(apps[idx].Status) {
			apps[idx].Status = newStatus
		}
		if role != "" && apps[idx].Role == "" {
			apps[idx].Role = role
		}
		changed = true
	}
	if changed {
		if err := p.Save(apps); err != nil {
			return nil, false, err
		}
	}
	return apps, changed, nil
}

type FunnelStats struct {
	Applied    int
	HumanReply int
	ATSReject  int
	Silent14d  int
}

func (p *Pipeline) Funnel(now time.Time) FunnelStats {
	apps, err := p.Load()
	if err != nil {
		return FunnelStats{}
	}
	fs := FunnelStats{}
	for _, a := range apps {
		switch a.Status {
		case StatusRejected:
			fs.ATSReject++
		case StatusInterview, StatusOffer:
			fs.HumanReply++
		default:
			fs.Applied++
			if a.LastSignal != nil && now.Sub(*a.LastSignal) > 14*24*time.Hour {
				fs.Silent14d++
			}
		}
	}
	return fs
}

func rank(status string) int {
	switch status {
	case StatusApplied:
		return 1
	case StatusAck:
		return 2
	case StatusSilent:
		return 2
	case StatusRejected:
		return 3
	case StatusInterview:
		return 4
	case StatusOffer:
		return 5
	}
	return 0
}

func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", "/")
}

func splitRow(line string) []string {
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	return strings.Split(line, "|")
}

func parseDate(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return &t
	}
	return nil
}

func sameDayPtr(a *time.Time, b time.Time) bool {
	if a == nil {
		return false
	}
	return a.YearDay() == b.YearDay() && a.Year() == b.Year()
}

func dirOfPath(path string) string {
	if i := strings.LastIndexByte(path, '/'); i > 0 {
		return path[:i]
	}
	return "."
}
