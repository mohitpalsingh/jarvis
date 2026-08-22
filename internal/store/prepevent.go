package store

import (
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
	if err := os.Remove(l.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range events {
		if err := NewLogAt(l.path).Append(e); err != nil {
			return err
		}
	}
	return nil
}

func (l *PrepEventLog) FindByName(name string) (*PrepEvent, error) {
	events, err := l.ReadAll()
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(name))
	for i := range events {
		if events[i].Done {
			continue
		}
		if strings.EqualFold(events[i].Name, name) || strings.Contains(strings.ToLower(events[i].Name), q) {
			return &events[i], nil
		}
	}
	return nil, nil
}
