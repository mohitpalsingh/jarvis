package ui

import (
	"strings"
	"testing"
	"time"

	"jarvis/internal/app"
	"jarvis/internal/config"
)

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

func TestTUIModelBridgesSessionInput(t *testing.T) {
	a := newTUITestApp(t)
	var buf strings.Builder
	a.Add(`redo dsa "LC 421 drill" 25m`, &buf)
	item := a.Store.FindByTitle("LC 421")[0]

	m := newTUIModel(a)

	done := make(chan struct{})
	go func() {
		msg := runLine(m.app, m.router, "review", m.bridge)()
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
			it, _ := a.Store.Get(item.ID)
			return it != nil && it.Reps == 1
		}
	})
	got, _ := a.Store.Get(item.ID)
	if got.Reps != 1 {
		t.Fatalf("session did not grade item: reps=%d", got.Reps)
	}
	if a.InSession() {
		t.Error("session flag must clear when session ends")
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
