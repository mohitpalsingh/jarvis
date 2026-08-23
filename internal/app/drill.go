package app

import (
	"sync"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// DrillState describes the timed blank-file exercise currently on screen.
type DrillState struct {
	Title   string
	Domain  string
	EstMin  int
	Started time.Time
}

// Remaining returns the time left on the drill's estimate clock (>= 0).
func (d DrillState) Remaining(now time.Time) time.Duration {
	budget := time.Duration(d.EstMin) * time.Minute
	left := budget - now.Sub(d.Started)
	if left < 0 {
		return 0
	}
	return left
}

// drillTracker is the app-side half of split-pane drill mode: sessions publish
// the item currently being drilled so the TUI can render a countdown pane and
// gate grade input until the timer runs.
type drillTracker struct {
	mu    sync.Mutex
	state *DrillState
}

func (a *App) SetDrill(item *engine.Item) {
	a.drill.mu.Lock()
	defer a.drill.mu.Unlock()
	a.drill.state = &DrillState{
		Title:   item.Title,
		Domain:  item.Domain,
		EstMin:  item.EstMinutes,
		Started: a.Now(),
	}
}

func (a *App) ClearDrill() {
	a.drill.mu.Lock()
	defer a.drill.mu.Unlock()
	a.drill.state = nil
}

func (a *App) ActiveDrill() (DrillState, bool) {
	a.drill.mu.Lock()
	defer a.drill.mu.Unlock()
	if a.drill.state == nil {
		return DrillState{}, false
	}
	return *a.drill.state, true
}
