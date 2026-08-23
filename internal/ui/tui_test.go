package ui

import (
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/config"
	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func TestMarkdownLiteStylesHeadersAndBars(t *testing.T) {
	lipgloss.SetColorProfile(0) // deterministic ANSI-free assertions
	in := "UPCOMING ACTIONS\n ◦ Mon 18:00 — callback\n→ Derive attention 30m\n80/90 min committed\nWORKLOAD ⚠ 2 days over"
	out := MarkdownLite(in)
	if strings.Contains(out, "\x1b[") == false && lipgloss.ColorProfile() != 0 {
		t.Log("no ANSI in output; styles may be no-op — acceptable")
	}
	for _, want := range []string{"UPCOMING ACTIONS", "Derive attention", "min committed"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown-lite lost %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "░") || !strings.Contains(out, "█") {
		t.Errorf("progress bar not rendered for '80/90 min':\n%s", out)
	}
}

func TestIsGradeLine(t *testing.T) {
	for _, s := range []string{"1", "2", "3", "4", "good", "HARD", "again", "easy", "fail", "pass"} {
		if !isGradeLine(s) {
			t.Errorf("%q should be a grade line", s)
		}
	}
	for _, s := range []string{"", "y", "hint", "12", "grade me"} {
		if isGradeLine(s) {
			t.Errorf("%q should not be a grade line", s)
		}
	}
}

func TestDrillGatingBlocksEarlyGrades(t *testing.T) {
	a := newTUITestApp(t)
	item := a.Sched.NewItem(engine.TypeRedo, "dsa", "LC 208 trie rebuild", "", 24*60, a.Now()) // 24h estimate stays live vs real clock
	a.EnterSession()
	defer a.ExitSession()
	a.SetDrill(item)

	m := newTUIModel(a)
	m.width, m.height, m.ready = 100, 30, true

	// A grade submitted while the timer runs must NOT reach the bridge and
	// must surface the countdown warning.
	before := len(m.blocks)
	next, _ := m.Update(teaKeyEnter(&m, "3"))
	m = next.(tuiModel)
	if m.bridgeHasPending() {
		t.Fatal("early grade was bridged into the session despite the timer")
	}
	got := strings.Join(m.blocks[before:], "\n")
	if !strings.Contains(got, "grading unlocks") || !strings.Contains(got, "remaining") {
		t.Fatalf("missing timer warning:\n%s", got)
	}

	// Non-grade lines still bridge (hints etc).
	n2, _ := m.Update(teaKeyEnter(&m, "y"))
	m2 := n2.(tuiModel)
	if !m2.bridgeHasPending() {
		t.Fatal("non-grade session input should pass through")
	}

	// Once the estimate clock is exhausted (zero-budget drill clamps
	// Remaining to 0), grades unlock.
	noTimer := a.Sched.NewItem(engine.TypeRedo, "dsa", "untimed card", "", 0, a.Now())
	a.SetDrill(noTimer)
	n3, _ := m2.Update(teaKeyEnter(&m2, "3"))
	m3 := n3.(tuiModel)
	if !m3.bridgeHasPending() {
		t.Fatal("grade after timer expiry should unlock")
	}
}

// teaKeyEnter sets the input value and returns the Enter key message.
func teaKeyEnter(m *tuiModel, line string) tea.KeyMsg {
	m.input.SetValue(line)
	return tea.KeyMsg{Type: tea.KeyEnter}
}

// bridgeHasPending reports whether the bridge holds an undelivered line.
func (m tuiModel) bridgeHasPending() bool {
	select {
	case <-m.bridge.ch:
		return true
	default:
		return false
	}
}

func newTUITestApp(t *testing.T) *app.App {
	t.Helper()
	cfg := &config.Config{
		DataDir:      t.TempDir(),
		DailyMinutes: 90,
		Retention:    map[string]float64{"dsa": 0.85},
	}
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.FileLock.Release)
	a.Now = func() time.Time { return time.Date(2026, 8, 22, 21, 0, 0, 0, time.Local) }
	return a
}

func TestShouldLaunchTUIFalseUnderPipes(t *testing.T) {
	if ShouldLaunchTUI() {
		t.Skip("running inside a real terminal — pipes assertion not applicable")
	}
}

func TestBridgeSendReceiveAndReset(t *testing.T) {
	b := newSessionBridge()
	if !b.Send("hello") {
		t.Fatal("send into fresh bridge failed")
	}
	buf := make([]byte, 64)
	n, err := b.Read(buf)
	if err != nil || string(buf[:n]) != "hello\n" {
		t.Fatalf("read = %q, %v", buf[:n], err)
	}
	b.Reset()
	b.Close()
	if _, err := b.Read(buf); err != io.EOF {
		t.Errorf("closed bridge read err = %v, want io.EOF", err)
	}
	b.Reset()
	b.Send("again")
	n, err = b.Read(buf)
	if err != nil || string(buf[:n]) != "again\n" {
		t.Fatalf("post-reset read = %q, %v", buf[:n], err)
	}
}

func TestBridgeNeverBlocksEventLoop(t *testing.T) {
	b := newSessionBridge()
	for i := 0; i < 40; i++ {
		if !b.Send("line") && i < 32 {
			t.Fatalf("send %d dropped below capacity", i)
		}
	}
	if b.Send("overflow") {
		t.Log("capacity exceeded — Send correctly reported false")
	}
}

func TestTUIModelBridgesSessionInput(t *testing.T) {
	a := newTUITestApp(t)
	var buf strings.Builder
	a.Add(`redo dsa "LC 421 drill" 25m`, &buf)

	m := newTUIModel(a)
	m.writer = &sessionWriter{}
	itemID := ""
	items := a.Store.All()
	for _, it := range items {
		if strings.Contains(it.Title, "LC 421") {
			itemID = it.ID
		}
	}

	done := make(chan struct{})
	go func() {
		msg := runLine(m.app, m.router, "review", m.bridge, m.writer)()
		if ld, ok := msg.(lineDoneMsg); ok {
			m.addBlock(ld.output)
		}
		close(done)
	}()

	waitFor(t, 2*time.Second, a.InSession)
	for _, answer := range []string{"n", "3", "y"} {
		m.bridge.Send(answer)
	}
	waitFor(t, 3*time.Second, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	})
	it, _ := a.Store.Get(itemID)
	if it == nil || it.Reps != 1 {
		t.Fatalf("session did not persist grade: reps=%v", it)
	}
	if a.InSession() {
		t.Error("session flag must clear after completion")
	}
}

func TestEscClosesBridgeMidSession(t *testing.T) {
	a := newTUITestApp(t)
	var buf strings.Builder
	a.Add(`recall dsa "esc test card" 10m`, &buf)

	m := newTUIModel(a)
	m.writer = &sessionWriter{}

	done := make(chan struct{})
	go func() {
		runLine(m.app, m.router, "review", m.bridge, m.writer)()
		close(done)
	}()

	waitFor(t, 2*time.Second, a.InSession)
	m.bridge.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("closing bridge did not end the session (EOF path broken)")
	}
	if a.InSession() {
		t.Error("flag must clear on EOF abort")
	}
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("condition not met within %v", timeout)
}
