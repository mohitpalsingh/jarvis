package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BadFile describes an item markdown file that failed to parse at load time.
type BadFile struct {
	Path string
	Err  error
}

// Quarantine moves an unparsable data file into <root>/quarantine so it can
// never block the pipeline again, preserving the original bytes plus a
// sidecar .reason.txt explaining why it was moved and how to restore it.
// Returns the new path of the moved file.
func Quarantine(root, path, reason string) (string, error) {
	qDir := filepath.Join(root, "quarantine")
	if err := os.MkdirAll(qDir, 0o755); err != nil {
		return "", err
	}
	base := filepath.Base(path)
	stamp := time.Now().Format("20060102-150405")
	dst := filepath.Join(qDir, stamp+"-"+base)
	for i := 2; ; i++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", err
		}
		dst = filepath.Join(qDir, fmt.Sprintf("%s-%s-%d", stamp, base, i))
	}
	if err := os.Rename(path, dst); err != nil {
		return "", err
	}
	note := fmt.Sprintf("quarantined from: %s\nat: %s\nreason: %s\nrestore: repair the file, then move it back under items/<domain>/\n",
		path, time.Now().Format(time.RFC3339), strings.TrimSpace(reason))
	if err := os.WriteFile(dst+".reason.txt", []byte(note), 0o644); err != nil {
		return dst, fmt.Errorf("moved, but could not write reason note: %w", err)
	}
	return dst, nil
}
