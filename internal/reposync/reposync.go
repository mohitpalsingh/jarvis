// Package reposync derives jarvis items from raw artifacts in the larger
// engineering repo. One-way, idempotent, provenance-tracked:
//
//   - Repo files are the SOURCE OF TRUTH for raw data (solutions, practice
//     transcripts, concept notes). Jarvis items derived from them carry a
//     deterministic ID (hash of the repo-relative path) so re-running sync
//     updates in place and never duplicates.
//   - Meta (rubrics, question banks, readiness gates) lives in jarvis
//     data/meta/ — synced INTO the repo never happens; the repo is read-only.
//   - Deleting a source file retires its derived item on next sync.
//
// Derived items are tagged "repo" + "repo:<relpath>" so users and agents can
// tell them apart from hand-created ones.
package reposync

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// Source describes a repo directory that feeds derivation rules.
type Source struct {
	Path string // absolute path to the engineering repo root or subdir
}

// Result summarizes one sync run.
type Result struct {
	Created int // new items
	Updated int // body/title refreshed on existing items
	Retired int // source gone -> item deleted
	Skipped int // unchanged
}

const (
	provenanceTagPrefix = "repo:"
	repoTag             = "repo"
)

// idFromPath derives a stable item ID from the repo-relative path.
func idFromPath(rel string, kind string) string {
	h := sha256.Sum256([]byte(kind + ":" + rel))
	return "rp" + hex.EncodeToString(h[:])[:14]
}

func provenanceTag(rel string) string {
	return provenanceTagPrefix + rel
}

func hasTag(i *engine.Item, tag string) bool {
	for _, t := range i.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// rule is one derivation pattern over repo files.
type rule struct {
	kind    string // distinguishes derivations of the same file
	match   func(rel string) bool
	title   func(rel string) string
	body    func(rel string, content string) string
	domain  func(rel string) string
	typ     engine.ItemType
	estMin  int
	content func(abs string) (string, error)
}

var rules = []rule{
	{
		// DSA solutions: interview-prep/dsa/<topic>/<file>.cpp
		kind: "dsa-solution",
		match: func(rel string) bool {
			return strings.HasPrefix(rel, "interview-prep/dsa/") &&
				strings.HasSuffix(rel, ".cpp") &&
				filepath.Base(rel) != "template.cpp"
		},
		title: func(rel string) string {
			base := strings.TrimSuffix(filepath.Base(rel), ".cpp")
			topic := dsaTopic(rel)
			return fmt.Sprintf("Re-solve %s (%s)", base, topic)
		},
		body: func(rel, content string) string {
			hint := firstMeaningfulLine(content)
			out := fmt.Sprintf("Blank-file redo from repo artifact %s.", rel)
			if hint != "" && !strings.HasPrefix(strings.TrimSpace(content), "//") == false {
				out += "\nFirst line of your old solution: " + hint
			}
			return out
		},
		domain: func(rel string) string { return "dsa" },
		typ:    engine.TypeRedo,
		estMin: 30,
	},
	{
		// Practice session transcripts (HLD/LLD/behavioral): any .md under */practice/
		kind: "practice-session",
		match: func(rel string) bool {
			return strings.Contains(rel, "/practice/") && strings.HasSuffix(rel, ".md")
		},
		title: func(rel string) string {
			base := strings.TrimSuffix(filepath.Base(rel), ".md")
			area := practiceArea(rel)
			return fmt.Sprintf("Redo %s practice (%s)", area, base)
		},
		body: func(rel, content string) string {
			return fmt.Sprintf("Redo the session captured in %s.\nWeak areas noted in the transcript:\n%s",
				rel, weakSections(content))
		},
		domain: func(rel string) string { return practiceDomain(rel) },
		typ:    engine.TypeRedo,
		estMin: 40,
	},
	{
		// Concept notes: notes/concepts/<topic>.md
		kind: "concept-note",
		match: func(rel string) bool {
			return strings.HasPrefix(rel, "notes/concepts/") && strings.HasSuffix(rel, ".md")
		},
		title: func(rel string) string {
			topic := strings.TrimSuffix(filepath.Base(rel), ".md")
			return "Recall: " + strings.ReplaceAll(topic, "-", " ")
		},
		body: func(rel, content string) string {
			return fmt.Sprintf("Concept note at %s.\n\n%s", rel, outline(content, 12))
		},
		domain: func(rel string) string { return "dsa" },
		typ:    engine.TypeRecall,
		estMin: 10,
	},
}

func dsaTopic(rel string) string {
	parts := strings.Split(rel, "/")
	if len(parts) >= 3 {
		return parts[2]
	}
	return "general"
}

func practiceArea(rel string) string {
	l := rel
	switch {
	case strings.Contains(l, "system-design"), strings.Contains(l, "hld"):
		return "HLD"
	case strings.Contains(l, "low-level-design"), strings.Contains(l, "lld"):
		return "LLD"
	case strings.Contains(l, "behavioral"):
		return "behavioral"
	default:
		return filepath.Base(filepath.Dir(filepath.Dir(rel)))
	}
}

func practiceDomain(rel string) string {
	switch practiceArea(rel) {
	case "behavioral", "research":
		return "research"
	default:
		return "dsa"
	}
}

// weakSections pulls lines that look like grader criticism from a transcript.
func weakSections(content string) string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		lower := strings.ToLower(l)
		if strings.Contains(lower, "weak") || strings.Contains(lower, "missed") ||
			strings.Contains(lower, "failed") || strings.Contains(lower, "improve") ||
			strings.Contains(lower, "gap") {
			out = append(out, "- "+l)
			if len(out) >= 6 {
				break
			}
		}
	}
	if len(out) == 0 {
		return "(none flagged in transcript)"
	}
	return strings.Join(out, "\n")
}

// firstMeaningfulLine returns the first comment line in a cpp file.
func firstMeaningfulLine(content string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "//") {
			return strings.TrimPrefix(t, "// ")
		}
	}
	return ""
}

// outline extracts up to n markdown headings as an outline.
func outline(content string, n int) string {
	var heads []string
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "#") {
			heads = append(heads, strings.TrimSpace(line))
			if len(heads) >= n {
				break
			}
		}
	}
	return strings.Join(heads, "\n")
}

// Scan walks the repo and returns every candidate file (repo-relative posix paths).
func Scan(root string) ([]string, error) {
	var rels []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			switch name {
			case ".git", "node_modules", "jarvis", ".obsidian", ".claude", ".skills":
				return filepath.SkipDir
			}
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		rels = append(rels, filepath.ToSlash(rel))
		return nil
	})
	return rels, err
}

// Run performs a full sync: derive items per rule set, update/create/retire.
func Run(a storeSaver, src Source, now time.Time, w io.Writer) (*Result, error) {
	res := &Result{}
	rootAbs, err := filepath.Abs(src.Path)
	if err != nil {
		return res, err
	}
	rels, err := Scan(rootAbs)
	if err != nil {
		return res, fmt.Errorf("scan %s: %w", rootAbs, err)
	}

	seen := map[string]bool{} // item IDs touched this run
	for _, rel := range rels {
		for _, r := range rules {
			if !r.match(rel) {
				continue
			}
			abs := filepath.Join(rootAbs, filepath.FromSlash(rel))
			content, err := os.ReadFile(abs)
			if err != nil {
				fmt.Fprintf(w, "! skip %s (%v)\n", rel, err)
				continue
			}
			id := idFromPath(rel, r.kind)
			seen[id] = true
			title := r.title(rel)
			body := r.body(rel, string(content))
			domain := r.domain(rel)

			if existing, ok := a.Get(id); ok {
				changed := existing.Title != title || existing.Body != body || existing.Domain != domain
				if changed {
					existing.Title = title
					existing.Body = body
					existing.Domain = domain
					existing.EstMinutes = r.estMin
					if err := a.Save(existing); err != nil {
						return res, err
					}
					res.Updated++
					fmt.Fprintf(w, "~ updated [%s] %s\n", existing.Domain, title)
				} else {
					res.Skipped++
				}
				continue
			}
			item := a.NewItem(r.typ, domain, title, body, r.estMin, now)
			item.ID = id // deterministic provenance ID replaces random
			item.Tags = append(item.Tags, repoTag, provenanceTag(rel))
			if r.typ.IsSRS() {
				// Due immediately: fresh artifacts should enter review rotation.
				item.Due = now
			}
			if err := a.Save(item); err != nil {
				return res, err
			}
			res.Created++
			fmt.Fprintf(w, "+ created [%s/%s] %s\n", domain, item.Type, title)
		}
	}

	// Retire items whose sources vanished.
	for _, item := range a.All() {
		if !hasTag(item, repoTag) {
			continue
		}
		if seen[item.ID] {
			continue
		}
		rel := ""
		for _, t := range item.Tags {
			if strings.HasPrefix(t, provenanceTagPrefix) {
				rel = strings.TrimPrefix(t, provenanceTagPrefix)
			}
		}
		// Only retire if we can confirm the source is really gone (not a scan miss).
		if rel != "" {
			if _, err := os.Stat(filepath.Join(rootAbs, filepath.FromSlash(rel))); os.IsNotExist(err) {
				if err := a.Delete(item.ID); err != nil {
					return res, err
				}
				res.Retired++
				fmt.Fprintf(w, "- retired %s (source removed)\n", item.Title)
			}
		}
	}
	return res, nil
}

// storeSaver is the subset of *store.Store that reposync needs (plus
// Scheduler-backed NewItem provided by App).
type storeSaver interface {
	Get(id string) (*engine.Item, bool)
	All() []*engine.Item
	Save(*engine.Item) error
	Delete(id string) error
	NewItem(t engine.ItemType, domain, title, body string, est int, now time.Time) *engine.Item
}
