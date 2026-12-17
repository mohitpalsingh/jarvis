package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "empty.env"), "")
	t.Setenv("JARVIS_CONFIG", filepath.Join(dir, "empty.env"))
	t.Setenv("JARVIS_NOTIFY", "0")
	t.Setenv("JARVIS_DAILY_MINUTES", "90")
	t.Setenv("TMPDIR", dir)
	data := filepath.Join(dir, "data")
	t.Setenv("JARVIS_DATA_DIR", data)
	return data
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func invoke(t *testing.T, input string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, strings.NewReader(input), &out); err != nil {
		t.Fatalf("%v: %v; output: %s", args, err, &out)
	}
	return out.String()
}

func wantText(t *testing.T, output, expected string) {
	t.Helper()
	if !strings.Contains(output, expected) {
		t.Fatalf("wanted %q in %q", expected, output)
	}
}

func TestHelpVersionAndBadFlagsDoNotOpenData(t *testing.T) {
	data := withData(t)
	wantText(t, invoke(t, "", "--help"), "Usage: jarvis")
	wantText(t, invoke(t, "", "seed", "--help"), "Usage: jarvis seed")
	wantText(t, invoke(t, "", "--version"), "jarvis ")
	for _, args := range [][]string{
		{"--unknown"}, {"mcp", "extra"}, {"seed", "--pack"}, {"seed", "--pack=not-real"},
		{"doctor", "--fix"}, {"import", "backup.tar.gz.age"}, {"anki", "deck.apkg", "--domain"},
	} {
		err := run(args, strings.NewReader(""), &bytes.Buffer{})
		var badArgs usageError
		if !errors.As(err, &badArgs) {
			t.Fatalf("%v: wanted a usage error, got %v", args, err)
		}
	}
	if _, err := os.Stat(data); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("help, version or bad flags touched the data dir: %v", err)
	}
}

func TestSeedAndReviewFromRepo(t *testing.T) {
	data := withData(t)
	wantText(t, invoke(t, "", "seed", "--pack=faang-dsa"), `items seeded from pack "faang-dsa"`)
	stats := invoke(t, "", "stats")
	if !strings.HasPrefix(stats, "items: ") || strings.HasPrefix(stats, "items: 0 ") {
		t.Fatalf("seed pack did not persist items: %q", stats)
	}
	wantText(t, invoke(t, "", "seed", "--pack", "systems"), "data dir already has")

	root := filepath.Join(filepath.Dir(data), "engineering fixture")
	data = filepath.Join(filepath.Dir(data), "review-data")
	t.Setenv("JARVIS_DATA_DIR", data)
	writeFile(t, filepath.Join(root, "notes", "concepts", "synthetic-recall.md"), "# Synthetic concept\n\nFictional study material.\n")
	wantText(t, invoke(t, "", "sync", "repo", "--root", root), "1 created")
	wantText(t, invoke(t, "", "sync", "repo", "--root", root), "1 unchanged")
	wantText(t, invoke(t, "n\n3\n", "review"), "graded pass")
	wantText(t, invoke(t, "", "stats"), "items: 1 total")
	log, err := os.ReadFile(filepath.Join(data, "state", "review-log.jsonl"))
	if err != nil || !bytes.Contains(log, []byte("grade")) {
		t.Fatalf("review log not persisted: %q, %v", log, err)
	}
}

func TestMCPHasOnlyProtocolOutput(t *testing.T) {
	withData(t)
	result := invoke(t, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`+"\n", "mcp")
	if !strings.HasPrefix(result, `{"jsonrpc":"2.0","id":1,"result":`) || strings.Count(result, "\n") != 1 {
		t.Fatalf("unexpected MCP stdout: %q", result)
	}
}

func TestRestoreAndExportPreserveExistingData(t *testing.T) {
	data := withData(t)
	archive := filepath.Join(filepath.Dir(data), "study archive.tar.gz")
	writeFile(t, archive, "do not overwrite")
	added := invoke(t, "", "add", "recall", "dsa", "Recall due tomorrow in math", "5m")
	wantText(t, added, "added recall [dsa/")
	wantText(t, added, "Recall due tomorrow in math")
	var out bytes.Buffer
	if err := run([]string{"export", archive}, strings.NewReader(""), &out); err == nil {
		t.Fatal("export accepted an existing destination")
	}
	raw, err := os.ReadFile(archive)
	if err != nil || string(raw) != "do not overwrite" {
		t.Fatalf("existing archive was changed: %q, %v", raw, err)
	}
	archive = filepath.Join(filepath.Dir(data), "fresh archive.tar.gz")
	wantText(t, invoke(t, "", "export", archive), "exported")
	if err := run([]string{"import", archive}, strings.NewReader(""), &out); err == nil || !strings.Contains(err.Error(), "fresh data directory") {
		t.Fatalf("wanted an existing data safeguard, got %v", err)
	}
	t.Setenv("JARVIS_DATA_DIR", filepath.Join(filepath.Dir(data), "restored"))
	wantText(t, invoke(t, "", "import", archive), "imported")
	wantText(t, invoke(t, "", "stats"), "items: 1 total")
}
