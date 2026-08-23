package app

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Notifier abstracts desktop notifications (injectable for tests).
type Notifier func(title, body string) error

// OsaScriptNotifier sends macOS notification banners via osascript.
// Opt-in via JARVIS_NOTIFY=1; non-darwin returns nil silently.
func OsaScriptNotifier(title, body string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	script := fmt.Sprintf(`display notification %q with title %q`, body, title)
	return exec.Command("osascript", "-e", script).Start()
}

// NotifyIfConfigured fires a desktop notification for critical SLA breaches
// when the user opted in. Failures are silent — notifications must never
// break the briefing.
func (a *App) NotifyIfConfigured() {
	if a.Cfg.Notify != "1" && a.Cfg.Notify != "true" {
		return
	}
	if a.Notifier == nil {
		return
	}
	for _, s := range a.snapshot().SLAs {
		if s.Tier() >= 3 {
			_ = a.Notifier("jarvis: action overdue", s.Item.Title)
			return
		}
	}
}
