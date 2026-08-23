package store

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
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

// Path exposes the backing file path (used by tests and repair tooling).
func (l *Log) Path() string { return l.path }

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

// ParseStats describes how cleanly a JSONL log parses.
type ParseStats struct {
	Total    int   // non-empty lines
	Parsed   int   // lines that decoded as JSON objects
	BadLines []int // 1-based line numbers that failed
}

// ParseStats scans the raw log without materializing typed entries.
func (l *Log) ParseStats() ParseStats {
	var stats ParseStats
	lines, err := readLines(l.path)
	if err != nil {
		return stats
	}
	for i, line := range lines {
		if len(line) == 0 {
			continue
		}
		stats.Total++
		var v map[string]json.RawMessage
		if json.Unmarshal(line, &v) == nil && len(v) > 0 {
			stats.Parsed++
		} else {
			stats.BadLines = append(stats.BadLines, i+1)
		}
	}
	return stats
}

// Repair rewrites the log keeping only clean parseable lines. The original
// bytes are preserved under backupDir before anything is touched. Returns
// the number of dropped lines; a clean log is left untouched.
func (l *Log) Repair(backupDir string) (int, error) {
	lines, err := readLines(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	var kept [][]byte
	dropped := 0
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		var v map[string]json.RawMessage
		if json.Unmarshal(line, &v) == nil && len(v) > 0 {
			kept = append(kept, line)
		} else {
			dropped++
		}
	}
	if dropped == 0 {
		return 0, nil
	}
	if backupDir != "" {
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			return 0, err
		}
		backup := filepath.Join(backupDir,
			fmt.Sprintf("%s.broken-%s", filepath.Base(l.path), time.Now().Format("20060102-150405")))
		if err := copyFile(l.path, backup); err != nil {
			return 0, fmt.Errorf("backup failed, log left untouched: %w", err)
		}
	}
	tmp := l.path + ".repair.tmp"
	var buf bytes.Buffer
	for _, line := range kept {
		buf.Write(line)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, l.path); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return dropped, nil
}

// readLines returns the raw (trimmed-of-\r\n) lines of the log file.
func readLines(path string) ([][]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for _, line := range bytes.Split(raw, []byte("\n")) {
		out = append(out, bytes.TrimSuffix(line, []byte("\r")))
	}
	return out, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
