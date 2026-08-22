package lock

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAcquireAndConflict(t *testing.T) {
	dir := t.TempDir()
	l1, err := Acquire(dir)
	if err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}
	_, err = Acquire(dir)
	if err == nil {
		t.Fatal("second acquire must conflict while first is held")
	}
	l1.Release()

	l2, err := Acquire(dir)
	if err != nil {
		t.Fatalf("re-acquire after release failed: %v", err)
	}
	l2.Release()
}

func TestReleaseIdempotent(t *testing.T) {
	dir := t.TempDir()
	l, _ := Acquire(dir)
	l.Release()
	l.Release()
	if _, err := os.Stat(filepath.Join(dir, "state", ".lock")); err != nil {
		t.Errorf("lock file should persist after release: %v", err)
	}
}

func TestNilReceiverSafe(t *testing.T) {
	var l *FileLock
	l.Release()
}
