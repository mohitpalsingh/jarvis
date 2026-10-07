package reposync

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// fakeStore is a minimal in-memory storeSaver.
type fakeStore struct {
	items map[string]*engine.Item
}

func newFakeStore() *fakeStore { return &fakeStore{items: map[string]*engine.Item{}} }

func (f *fakeStore) Get(id string) (*engine.Item, bool) { i, ok := f.items[id]; return i, ok }
func (f *fakeStore) All() []*engine.Item {
	out := []*engine.Item{}
	for _, i := range f.items {
		out = append(out, i)
	}
	return out
}
func (f *fakeStore) Save(i *engine.Item) error  { f.items[i.ID] = i; return nil }
func (f *fakeStore) Delete(id string) error     { delete(f.items, id); return nil }
func (f *fakeStore) NewItem(t engine.ItemType, domain, title, body string, est int, now time.Time) *engine.Item {
	return &engine.Item{ID: "tmp", Type: t, Domain: domain, Title: title, Body: body,
		Tags: []string{}, EstMinutes: est, CreatedAt: now}
}

func seedRepo(t *testing.T) (root string) {
	t.Helper()
	root = t.TempDir()
	must := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("interview-prep/dsa/graphs/LC421-max-xor.cpp", "// trie xor pair\nint main(){}\n")
	must("notes/concepts/heap-priority-queue.md", "# Heap\n## Notes\n- heapify\n")
	must("interview-prep/system-design/practice/2026-08-20-rate-limiter.md",
		"# session\nweak: estimation depth\nmissed: back-of-envelope math\n")
	must("profile/resume-2026.md", "# resume — not derivable\n")
	return root
}

func TestRunCreatesDerivedItems(t *testing.T) {
	root := seedRepo(t)
	st := newFakeStore()
	var out bytes.Buffer
	res, err := Run(st, Source{Path: root}, time.Now(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 3 {
		t.Fatalf("want 3 created, got %d\n%s", res.Created, out.String())
	}
	// Verify deterministic ID stability: rerun must not duplicate.
	res2, err := Run(st, Source{Path: root}, time.Now(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Created != 0 || res2.Skipped != 3 {
		t.Fatalf("rerun should be no-op: %+v", res2)
	}
	if len(st.items) != 3 {
		t.Fatalf("item count drifted: %d", len(st.items))
	}
}

func TestRunRetiresRemovedSource(t *testing.T) {
	root := seedRepo(t)
	st := newFakeStore()
	var out bytes.Buffer
	if _, err := Run(st, Source{Path: root}, time.Now(), &out); err != nil {
		t.Fatal(err)
	}
	before := len(st.items)

	if err := os.Remove(filepath.Join(root, "interview-prep/dsa/graphs/LC421-max-xor.cpp")); err != nil {
		t.Fatal(err)
	}
	res, err := Run(st, Source{Path: root}, time.Now(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Retired != 1 || len(st.items) != before-1 {
		t.Fatalf("retire failed: %+v (%d items left)", res, len(st.items))
	}
}

func TestRunUpdatesChangedBody(t *testing.T) {
	root := seedRepo(t)
	st := newFakeStore()
	var out bytes.Buffer
	if _, err := Run(st, Source{Path: root}, time.Now(), &out); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "notes/concepts/heap-priority-queue.md")
	os.WriteFile(p, []byte("# Heap\n## Updated section\n- sift up/down\n"), 0o644)

	res, err := Run(st, Source{Path: root}, time.Now(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated != 1 {
		t.Fatalf("expected 1 update, got %+v", res)
	}
	for _, i := range st.items {
		if i.Type == engine.TypeRecall && !bytes.Contains([]byte(i.Body), []byte("Updated section")) {
			t.Fatalf("recall card body stale:\n%s", i.Body)
		}
	}
}

func TestIDStabilityAcrossPaths(t *testing.T) {
	a := idFromPath("interview-prep/dsa/graphs/x.cpp", "dsa-solution")
	b := idFromPath("interview-prep/dsa/graphs/x.cpp", "dsa-solution")
	c := idFromPath("interview-prep/dsa/graphs/y.cpp", "dsa-solution")
	if a != b {
		t.Fatal("same path+kind must yield same id")
	}
	if a == c {
		t.Fatal("different paths must differ")
	}
	if idFromPath("x.md", "practice-session") == idFromPath("x.md", "concept-note") {
		t.Fatal("same file, different derivation kinds must not collide")
	}
}

func TestScanExcludesJarvisAndGit(t *testing.T) {
	root := seedRepo(t)
	must := func(rel, content string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(content), 0o644)
	}
	must("jarvis/data/items/dsa/x.md", "---\n---\nshould be excluded")
	must(".git/config", "excluded")

	rels, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if filepath.HasPrefix(r, "jarvis") || filepath.HasPrefix(r, ".git") {
			t.Fatalf("scan leaked excluded dir: %s", r)
		}
	}
}
