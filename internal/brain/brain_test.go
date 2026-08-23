package brain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func setup(t *testing.T) (*Brain, *store.Store, *engine.Scheduler) {
	t.Helper()
	dir := t.TempDir()
	sched := engine.NewScheduler(map[string]float64{"dsa": 0.85})
	st, err := store.Open(dir, sched)
	if err != nil {
		t.Fatal(err)
	}
	return New(dir, st, sched), st, sched
}

func TestCaptureAndReadInbox(t *testing.T) {
	b, _, _ := setup(t)
	now := time.Now()
	if err := b.Capture("spaced repetition beats cramming #idea #learning", now); err != nil {
		t.Fatal(err)
	}
	if err := b.Capture("ask Riya about MTS comp split", now); err != nil {
		t.Fatal(err)
	}
	entries, err := b.ReadInbox()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	if !strings.Contains(entries[0].Text, "spaced repetition beats cramming") {
		t.Errorf("text mangled: %q", entries[0].Text)
	}
	if len(entries[0].Tags) != 2 || entries[0].Tags[0] != "idea" {
		t.Errorf("tags wrong: %v", entries[0].Tags)
	}
}

func TestPromoteInboxCreatesItem(t *testing.T) {
	b, st, _ := setup(t)
	now := time.Now()
	b.Capture("derive softmax gradient by hand #math", now)
	entries, _ := b.ReadInbox()

	item, err := b.PromoteInbox(entries[0].LineNo, "math")
	if err != nil {
		t.Fatal(err)
	}
	if item.Title == "" || !strings.Contains(item.Body, "softmax") {
		t.Errorf("item content wrong: %q / %q", item.Title, item.Body)
	}
	if len(item.Tags) != 1 || item.Tags[0] != "math" {
		t.Errorf("tags: %v", item.Tags)
	}
	left, _ := b.ReadInbox()
	if len(left) != 0 {
		t.Errorf("inbox should be empty after promote, got %d", len(left))
	}
	if _, ok := st.Get(item.ID); !ok {
		t.Error("promoted item missing from store")
	}
}

func TestSearchAcrossSources(t *testing.T) {
	b, st, sched := setup(t)
	now := time.Now()

	item := sched.NewItem(engine.TypeRedo, "dsa", "LC 421 Maximum XOR of Two Numbers", "trie + bitmask", 25, now)
	st.Save(item)

	notePath := filepath.Join(b.dataDir, "notes", "tries.md")
	os.MkdirAll(filepath.Dir(notePath), 0o755)
	os.WriteFile(notePath, []byte("# Tries\n\nTries power prefix search; see [[LC 421 Maximum XOR]] for xor trick.\n"), 0o644)

	hits, err := b.Search("trie", 10)
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]bool{}
	for _, h := range hits {
		sources[h.Source] = true
	}
	if !sources["item:redo"] {
		t.Errorf("search missed item source: %+v", hits)
	}
	if !sources["note"] {
		t.Errorf("search missed note source: %+v", hits)
	}
}

func TestRememberGroupsAndLinks(t *testing.T) {
	b, _, _ := setup(t)
	dir := b.dataDir
	os.MkdirAll(filepath.Join(dir, "notes"), 0o755)
	os.WriteFile(filepath.Join(dir, "notes", "attention.md"), []byte("# Attention\n\nscaled dot product [[math-notes]]\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes", "math-notes.md"), []byte("# Math notes\n\nattention is all you need\n"), 0o644)

	grouped, links, err := b.Remember("attention", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(grouped["note"]) == 0 {
		t.Fatalf("expected note hits, got %+v", grouped)
	}
	foundLink := false
	for _, l := range links {
		if strings.Contains(l, "math-notes") {
			foundLink = true
		}
	}
	if !foundLink {
		t.Errorf("wikilink not surfaced: %v", links)
	}
}

func TestIndexCorpusAndSearch(t *testing.T) {
	b, _, _ := setup(t)
	external := t.TempDir()
	os.WriteFile(filepath.Join(external, "concepts.md"), []byte("# Concepts\n\nbackpressure in kafka streams\n"), 0o644)

	n, err := b.IndexCorpus([]string{external})
	if err != nil || n != 1 {
		t.Fatalf("indexed %d docs, err=%v", n, err)
	}
	hits, err := b.Search("kafka backpressure", 5)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range hits {
		if h.Source == "corpus" && strings.Contains(h.Title, "Concepts") {
			found = true
		}
	}
	if !found {
		t.Errorf("corpus doc not found via search: %+v", hits)
	}
}

func TestAppendJournalIdempotentHeader(t *testing.T) {
	b, _, _ := setup(t)
	day := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	if err := b.AppendJournal(day, "briefing", "3 items due"); err != nil {
		t.Fatal(err)
	}
	if err := b.AppendJournal(day, "evening", "all done"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(b.dataDir, "journal", "2026-08-22.md"))
	out := string(raw)
	if strings.Count(out, "# Journal ") != 1 {
		t.Error("duplicate journal header")
	}
	if !strings.Contains(out, "## briefing") || !strings.Contains(out, "## evening") {
		t.Errorf("sections missing:\n%s", out)
	}
}

func TestWriteNote(t *testing.T) {
	b, _, _ := setup(t)
	path, err := b.WriteNote("Offer Negotiation", "get full RSU breakdown first")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "# Offer Negotiation") || !strings.Contains(string(raw), "RSU breakdown") {
		t.Errorf("note content wrong:\n%s", raw)
	}
}
