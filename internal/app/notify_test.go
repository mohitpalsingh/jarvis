package app

import (
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

func TestNotifyFiresOnlyOnTier3AndOptIn(t *testing.T) {
	a := newTestApp(t)
	var fired []string
	a.Notifier = func(title, body string) error {
		fired = append(fired, title+"|"+body)
		return nil
	}

	sla := a.Sched.NewItem(engine.TypeSLA, "hunt", "overdue recruiter reply", "", 5, a.Now())
	past := a.Now().Add(-48 * time.Hour)
	sla.SLADue = &past
	a.Store.Save(sla)

	a.Cfg.Notify = "0"
	a.NotifyIfConfigured()
	if len(fired) != 0 {
		t.Error("fired while opt-out")
	}

	a.Cfg.Notify = "1"
	a.NotifyIfConfigured()
	if len(fired) != 1 || !strings.Contains(fired[0], "overdue") {
		t.Errorf("notification wrong: %v", fired)
	}
	a.NotifyIfConfigured()
	if len(fired) != 2 {
		t.Errorf("second briefing should notify again: %v", len(fired))
	}
}
