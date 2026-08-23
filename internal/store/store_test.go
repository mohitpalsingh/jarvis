package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func testItem(t *testing.T, s *engine.Scheduler, now time.Time) *engine.Item {
	t.Helper()
	it := s.NewItem(engine.TypeRedo, "dsa", "LC 208: Implement Trie", "blank file, 25 min", 25, now)
	due := now.Add(48 * time.Hour)
	it.SLADue = &due
	return it
}

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	sched := engine.NewScheduler(map[string]float64{"dsa": 0.85})
	st, err := Open(dir, sched)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 22, 21, 30, 0, 0, time.Local)
	item := testItem(t, sched, now)
	if err := st.Save(item); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(dir, sched)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := reopened.Get(item.ID)
	if !ok {
		t.Fatal("item not found after reopen")
	}
	if got.Title != item.Title || got.Domain != "dsa" || got.EstMinutes != 25 {
		t.Errorf("mismatch: %+v", got)
	}
	if got.SLADue == nil || !got.SLADue.Equal(*item.SLADue) {
		t.Errorf("SLADue mismatch: %v vs %v", got.SLADue, item.SLADue)
	}
	if len(reopened.All()) != 1 {
		t.Errorf("All() = %d items, want 1", len(reopened.All()))
	}
}

func TestSaveAfterSRSStateChange(t *testing.T) {
	dir := t.TempDir()
	sched := engine.NewScheduler(map[string]float64{"math": 0.9})
	st, _ := Open(dir, sched)
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.Local)
	item := sched.NewItem(engine.TypeRecall, "math", "attention mechanics", "", 10, now)
	sched.Review(item, engine.GradeGood, now)
	sched.Review(item, engine.GradeGood, now.Add(10*time.Minute))
	if err := st.Save(item); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(st.files[item.ID])
	content := string(raw)
	if content[:4] != "---\n" {
		t.Error("file must start with frontmatter")
	}

	reopened, _ := Open(dir, sched)
	got, _ := reopened.Get(item.ID)
	if got.Reps != 2 || got.Stability <= 0 {
		t.Errorf("srs state lost: reps=%d stability=%f", got.Reps, got.Stability)
	}
	rNew, _ := reopened.sched.Retrievability(got, now.Add(time.Hour))
	rOld, _ := sched.Retrievability(item, now.Add(time.Hour))
	if diff := rNew - rOld; diff > 0.01 || diff < -0.01 {
		t.Errorf("retrievability differs after roundtrip: %v vs %v", rNew, rOld)
	}
}

func TestFindByTitleFuzzy(t *testing.T) {
	dir := t.TempDir()
	sched := engine.NewScheduler(nil)
	st, _ := Open(dir, sched)
	now := time.Now()
	for _, title := range []string{
		"LC 208 Implement Trie",
		"LC 421 Maximum XOR",
		"Salesforce callback prep",
		"attention mechanics by hand",
	} {
		it := sched.NewItem(engine.TypeRedo, "dsa", title, "", 20, now)
		st.Save(it)
	}
	cases := []struct {
		query   string
		wantHit bool
		wantTop string
	}{
		{"trie", true, "LC 208 Implement Trie"},
		{"LC 421", true, "LC 421 Maximum XOR"},
		{"salesforce", true, "Salesforce callback prep"},
		{"zzz-nonexistent", false, ""},
	}
	for _, c := range cases {
		matches := st.FindByTitle(c.query)
		if c.wantHit && len(matches) == 0 {
			t.Errorf("%q: no matches", c.query)
			continue
		}
		if !c.wantHit {
			if len(matches) != 0 {
				t.Errorf("%q: expected no matches, got %d", c.query, len(matches))
			}
			continue
		}
		if matches[0].Title != c.wantTop {
			t.Errorf("%q: top = %q, want %q", c.query, matches[0].Title, c.wantTop)
		}
	}
}

func TestLogAppendRead(t *testing.T) {
	dir := t.TempDir()
	log := NewLog(dir, "review-log.jsonl")
	now := time.Date(2026, 8, 22, 10, 0, 0, 0, time.Local)
	for i, g := range []int{3, 1, 2} {
		if err := log.Append(ReviewEntry{At: now.Add(time.Duration(i) * time.Hour), ItemID: "x", Grade: g}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := NewLog(dir, "review-log.jsonl").ReadReviews()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}
	if entries[1].Grade != 1 {
		t.Errorf("entry 1 grade = %d, want 1", entries[1].Grade)
	}
	empty, err := NewLog(t.TempDir(), "none.jsonl").ReadEvents()
	if err != nil || empty != nil {
		t.Errorf("missing log should return nil,nil; got %v, %v", empty, err)
	}
}

func TestSlugifyAndPath(t *testing.T) {
	dir := t.TempDir()
	st, _ := Open(dir, engine.NewScheduler(nil))
	it := &engine.Item{ID: "abcd1234", Domain: "research", Title: "Blog: Attention From Scratch — Part 1!"}
	path := st.itemPath(it)
	want := filepath.Join(dir, "items", "research", "abcd1234-blog-attention-from-scratch-part-1.md")
	if path != want {
		t.Errorf("path = %s\nwant   %s", path, want)
	}
}
