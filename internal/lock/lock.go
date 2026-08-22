package lock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

type FileLock struct {
	f    *os.File
	held bool
}

func Acquire(dataDir string) (*FileLock, error) {
	if err := os.MkdirAll(filepath.Join(dataDir, "state"), 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dataDir, "state", ".lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("another jarvis process holds the lock (%s) — close it or remove stale holder", path)
	}
	f.Truncate(0)
	f.Seek(0, 0)
	fmt.Fprintf(f, "%d\n", os.Getpid())
	return &FileLock{f: f, held: true}, nil
}

func (l *FileLock) Held() bool { return l != nil && l.held }

func (l *FileLock) Release() {
	if l == nil || l.f == nil {
		return
	}
	syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	l.f.Close()
	l.f = nil
	l.held = false
}
