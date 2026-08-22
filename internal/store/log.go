package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"jarvis/internal/engine"
)

type ReviewEntry struct {
	At            time.Time       `json:"at"`
	ItemID        string          `json:"item_id"`
	ItemType      engine.ItemType `json:"item_type"`
	Domain        string          `json:"domain"`
	Title         string          `json:"title"`
	Grade         int             `json:"grade"`
	Stability     float64         `json:"stability_after"`
	Due           time.Time       `json:"due_after"`
	ScheduledDays uint64          `json:"scheduled_days"`
}

type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Ref     string    `json:"ref,omitempty"`
	Summary string    `json:"summary"`
}

type Log struct {
	mu   sync.Mutex
	path string
}

func NewLog(root, name string) *Log {
	return &Log{path: filepath.Join(root, "state", name)}
}

// NewLogAt targets an exact file path without appending the state segment.
func NewLogAt(path string) *Log {
	return &Log{path: path}
}

func (l *Log) Append(v any) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}

func readJSONL[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var v T
		if err := json.Unmarshal(line, &v); err != nil {
			return out, fmt.Errorf("%s: %w", path, err)
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

func (l *Log) ReadReviews() ([]ReviewEntry, error) {
	return readJSONL[ReviewEntry](l.path)
}

func (l *Log) ReadEvents() ([]Event, error) {
	return readJSONL[Event](l.path)
}

// Count returns the number of records in the log without decoding payloads.
func (l *Log) Count() int {
	entries, err := readJSONL[json.RawMessage](l.path)
	if err != nil {
		return -1
	}
	return len(entries)
}
