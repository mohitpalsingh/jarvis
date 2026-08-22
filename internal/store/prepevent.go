package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type PrepEvent struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Date      time.Time `json:"date"`
	Domains   []string  `json:"domains,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Done      bool      `json:"done,omitempty"`
}

type PrepEventLog struct {
	path string
}

func NewPrepEventLog(dataDir string) *PrepEventLog {
	return &PrepEventLog{path: filepath.Join(dataDir, "state", "prep-events.jsonl")}
}

func (l *PrepEventLog) Append(e PrepEvent) error {
	return NewLogAt(l.path).Append(e)
}

func (l *PrepEventLog) ReadAll() ([]PrepEvent, error) {
	return readJSONL[PrepEvent](l.path)
}

func (l *PrepEventLog) Rewrite(events []PrepEvent) error {
	var b strings.Builder
	for _, e := range events {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}

// FindByName resolves in two passes: exact name, then ID prefix, then
// substring — so an exact match never loses to an earlier substring.
func (l *PrepEventLog) FindByName(name string) (*PrepEvent, error) {
	events, err := l.ReadAll()
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(name))
	var substring *PrepEvent
	for i := range events {
		if events[i].Done {
			continue
		}
		if strings.EqualFold(events[i].Name, name) {
			return &events[i], nil
		}
		if substring == nil && strings.HasPrefix(events[i].ID, q) {
			substring = &events[i]
			continue
		}
		if substring == nil && strings.Contains(strings.ToLower(events[i].Name), q) {
			substring = &events[i]
		}
	}
	return substring, nil
}
