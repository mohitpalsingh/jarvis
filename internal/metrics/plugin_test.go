package metrics

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPluginCollectorExecutesAndParses(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "myplugin")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'sleeprating\\tweekly sleep\\t42\\thours slept\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	collectors := DiscoverPlugins(dir)
	if len(collectors) != 1 {
		t.Fatalf("discovered %d plugins, want 1", len(collectors))
	}
	snaps, err := collectors[0].Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snaps[0].Source != "sleeprating" || snaps[0].Value != 42 || snaps[0].Detail != "hours slept" {
		t.Errorf("snapshot wrong: %+v", snaps[0])
	}
}

func TestPluginNonExecutableSkipped(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(dir, "runnable.sh"), []byte("#!/bin/sh\n"), 0o755)
	if got := len(DiscoverPlugins(dir)); got != 1 {
		t.Errorf("discovered %d, want 1 (only executables)", got)
	}
}
