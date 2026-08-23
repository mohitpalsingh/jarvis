package app

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mohitpalsingh/jarvis/internal/brief"
)

// Day renders the single-scroll daily view: briefing, full queue, pipeline,
// workload, journal tail.
func (a *App) Day(w io.Writer) {
	in := a.renderBriefing(w)
	fmt.Fprintln(w)

	if len(in.Snap.Queue) > 0 || len(in.Snap.Slipped) > 0 {
		fmt.Fprintf(w, "QUEUE (%d due · %d slipped · %d/%dm committed)\n",
			len(in.Snap.Queue), len(in.Snap.Slipped), in.Snap.UsedMinutes, a.Cfg.DailyMinutes)
		for _, q := range in.Snap.Queue {
			fmt.Fprintf(w, " → %-44s %-9s %2dm\n", brief.Truncate(q.Item.Title, 44), q.Item.Domain, q.Item.EstMinutes)
		}
		for _, q := range in.Snap.Slipped {
			fmt.Fprintf(w, " … %-44s slips\n", brief.Truncate(q.Item.Title, 44))
		}
		fmt.Fprintln(w)
	}
	a.RenderWorkload(w)
	a.Hunt(w)
	a.journalTail(w)
}

func (a *App) journalTail(w io.Writer) {
	path := fmt.Sprintf("%s/journal/%s.md", a.Cfg.DataDir, a.Now().Format("2006-01-02"))
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	start := 0
	if len(lines) > 12 {
		start = len(lines) - 12
	}
	fmt.Fprintf(w, "\nJOURNAL (tail)\n")
	for _, l := range lines[start:] {
		fmt.Fprintf(w, " %s\n", l)
	}
}
