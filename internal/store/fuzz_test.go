package store

import (
	"os"
	"testing"
)

// FuzzLoadItem hammers the frontmatter parser — it must never panic, only
// return errors on malformed input.
func FuzzLoadItem(f *testing.F) {
	seeds := []string{
		"---\nid: abcd1234\ntype: redo\ndomain: dsa\ntitle: hi\n---\nbody",
		"---\nbad yaml: [\n---\n",
		"no frontmatter at all",
		"---\nunterminated",
		"---\ntitle: \"unclosed\n---\nx",
		"---\nest_minutes: notanumber\ntype: recall\nid: x\n domain: math\ntitle: y\ncreated: 2026-08-23T00:00:00Z\n---\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		dir := t.TempDir()
		path := dir + "/item.md"
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Skip()
		}
		_, _ = LoadItem(path)
	})
}
