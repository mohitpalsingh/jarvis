package brain

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestPromoteStripsCaptureDecorations(t *testing.T) {
	b, st, _ := setup(t)
	b.Capture("kafka ISR min.insync.replicas semantics #dsa #kafka", time.Date(2026, 8, 22, 10, 0, 0, 0, time.Local))
	entries, _ := b.ReadInbox()

	item, err := b.PromoteInbox(entries[0].LineNo, "dsa")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(item.Title, "2026-08-22") || strings.Contains(item.Title, "·") {
		t.Errorf("timestamp leaked into title: %q", item.Title)
	}
	if strings.Contains(item.Body, "#dsa") || strings.Contains(item.Body, "· #kafka") {
		t.Errorf("tags leaked into body: %q", item.Body)
	}
	if !strings.Contains(item.Body, "kafka ISR") {
		t.Errorf("content lost: %q", item.Body)
	}
	if len(item.Tags) != 2 {
		t.Errorf("tags = %v, want [dsa kafka]", item.Tags)
	}
	if _, ok := st.Get(item.ID); !ok {
		t.Error("item not saved")
	}
}

func TestCaptureMultilineCollapses(t *testing.T) {
	b, _, _ := setup(t)
	err := b.Capture("line one\nline two\n\nline three", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	raw, errr := os.ReadFile(b.InboxPath())
	if errr != nil {
		t.Fatal(errr)
	}
	if strings.Count(string(raw), "\n") != 1 {
		t.Errorf("multiline capture broke inbox format: %q", raw)
	}
	entries, _ := b.ReadInbox()
	if len(entries) != 1 || !strings.Contains(entries[0].Text, "line three") {
		t.Errorf("content lost in collapse: %+v", entries)
	}
}

func TestCorpusEditedFilesStillSearchable(t *testing.T) {
	b, _, _ := setup(t)
	dir := t.TempDir()
	os.WriteFile(dir+"/concepts.md", []byte("# Concepts\n\nbackpressure in kafka streams\n"), 0o644)
	b.IndexCorpus([]string{dir})

	future := time.Now().Add(2 * time.Second)
	os.Chtimes(dir+"/concepts.md", future, future)

	hits, err := b.Search("backpressure", 5)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range hits {
		if h.Source == "corpus" {
			found = true
		}
	}
	if !found {
		t.Error("edited corpus file vanished from search")
	}
}

func TestJournalSectionHeaderWrittenOnce(t *testing.T) {
	b, _, _ := setup(t)
	day := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	for i := 0; i < 5; i++ {
		if err := b.AppendJournal(day, "log", "entry"); err != nil {
			t.Fatal(err)
		}
	}
	raw, errr := os.ReadFile(day.Format("20060102"))
	if errr != nil {
		raw, errr = os.ReadFile(b.dataDir + "/journal/2026-08-22.md")
		if errr != nil {
			t.Fatal(errr)
		}
	}
	out := string(raw)
	if strings.Count(out, "## log") != 1 {
		t.Errorf("section header duplicated:\n%s", out)
	}
}
