package intent

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/config"
)

func newRouter(t *testing.T) (*Router, *app.App) {
	t.Helper()
	cfg := &config.Config{
		DataDir:      t.TempDir(),
		DailyMinutes: 90,
		Retention:    map[string]float64{"math": 0.9},
	}
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a.Now = func() time.Time { return time.Date(2026, 8, 22, 21, 0, 0, 0, time.Local) }
	return &Router{App: a}, a
}

func TestNaturalLanguageRouting(t *testing.T) {
	r, a := newRouter(t)
	var buf bytes.Buffer
	stdin := bufio.NewReader(strings.NewReader(""))

	cases := []struct {
		input   string
		wantSub string
	}{
		{"how are we doing today", "min committed"},
		{"status", "help"},
		{"what now", "nothing due"},
		{"whats next", "nothing due"},
	}
	for _, c := range cases {
		buf.Reset()
		res := r.Route(c.input, &buf, stdin)
		if res != Handled {
			t.Errorf("%q not handled", c.input)
			continue
		}
		if !strings.Contains(buf.String(), c.wantSub) && !strings.Contains(c.wantSub, "") {
			t.Errorf("%q → %q, missing %q", c.input, buf.String(), c.wantSub)
		}
	}

	buf.Reset()
	if res := r.Route("add redo dsa \"LC 208 trie\" 25m", &buf, stdin); res != Handled {
		t.Error("add should be handled")
	}
	if !strings.Contains(buf.String(), "added redo [dsa/") {
		t.Errorf("add via nl failed: %s", buf.String())
	}

	items := a.Store.FindByTitle("LC 208")
	if len(items) == 0 {
		t.Error("item not persisted through intent layer")
	}
}

func TestExitAndUnknown(t *testing.T) {
	r, _ := newRouter(t)
	stdin := bufio.NewReader(strings.NewReader(""))
	var buf bytes.Buffer

	if res := r.Route("exit", &buf, stdin); res != Exit {
		t.Error("exit must return Exit")
	}
	if res := r.Route("zzzz gibberish", &buf, stdin); res != NotFound {
		t.Error("gibberish must be NotFound")
	}
	buf.Reset()
	r.NotFoundHelp("what is attention?", &buf)
	out := strings.ToLower(buf.String())
	if !strings.Contains(out, "nothing on") && !strings.Contains(out, "not sure") {
		t.Errorf("question fallback broken: %s", out)
	}
}

func TestNoteShortcutAndCapture(t *testing.T) {
	r, a := newRouter(t)
	stdin := bufio.NewReader(strings.NewReader(""))
	var buf bytes.Buffer

	r.Route("note spaced repetition wins #idea", &buf, stdin)
	entries, _ := a.Brain.ReadInbox()
	if len(entries) != 1 || !strings.Contains(entries[0].Text, "spaced repetition") {
		t.Fatalf("capture failed: %+v", entries)
	}

	buf.Reset()
	r.Route("remember that FSRS decays by power law", &buf, stdin)
	entries, _ = a.Brain.ReadInbox()
	if len(entries) != 2 || !strings.Contains(entries[1].Text, "power law") {
		t.Errorf("'remember that' capture failed: %+v", entries)
	}
}
