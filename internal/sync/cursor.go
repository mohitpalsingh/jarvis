package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SyncPolicy configures IMAP hardening: which folder to read, an optional
// subject/from filter, and backoff behavior on failures.
type SyncPolicy struct {
	Folder        string        // default INBOX
	FolderInclude []string      // substring allowlist on From (empty = all)
	SinceCursor   time.Time     // last successful sync boundary
	MaxBackoff    time.Duration // cap for exponential retry delay
}

// CursorStore persists the last successful sync watermark so restarts never
// re-process (or silently skip) mail across jarvis sessions.
type CursorStore struct {
	mu   sync.Mutex
	path string
}

func NewCursorStore(dataDir string) *CursorStore {
	return &CursorStore{path: filepath.Join(dataDir, "state", "imap-cursor.json")}
}

type cursorFile struct {
	LastSuccess time.Time `json:"last_success"`
	Consecutive int       `json:"consecutive_failures"`
}

func (c *CursorStore) Load() cursorFile {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, err := os.ReadFile(c.path)
	if err != nil {
		return cursorFile{}
	}
	var cf cursorFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return cursorFile{}
	}
	return cf
}

func (c *CursorStore) SaveLastSuccess(at time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cf := c.loadLocked()
	cf.LastSuccess = at
	cf.Consecutive = 0
	return c.saveLocked(cf)
}

func (c *CursorStore) RecordFailure() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	cf := c.loadLocked()
	cf.Consecutive++
	_ = c.saveLocked(cf)
	return BackoffFor(cf.Consecutive, 30*time.Second)
}

func (c *CursorStore) loadLocked() cursorFile {
	raw, err := os.ReadFile(c.path)
	if err != nil {
		return cursorFile{}
	}
	var cf cursorFile
	json.Unmarshal(raw, &cf)
	return cf
}

func (c *CursorStore) saveLocked(cf cursorFile) error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}

// BackoffFor returns the delay before the next sync attempt after N
// consecutive failures: base * 2^(N-1), capped at max.
func BackoffFor(consecutive int, base time.Duration) time.Duration {
	if consecutive <= 0 {
		return 0
	}
	d := base
	for i := 1; i < consecutive; i++ {
		d *= 2
		if d >= 15*time.Minute {
			return 15 * time.Minute
		}
	}
	return d
}
