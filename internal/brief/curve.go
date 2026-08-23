package brief

import (
	"fmt"
	"io"
	"github.com/mohitpalsingh/jarvis/internal/store"
	"sort"
	"strings"
)

// RetentionCurve buckets srs reviews by the actual gap since that item's
// previous review, showing observed recall per aging bucket — the empirical
// forgetting curve from real grading behavior.
func RetentionCurve(w io.Writer, reviews []store.ReviewEntry) {
	bins := []struct {
		label      string
		minD, maxD float64
	}{
		{"0-3d", 0, 3},
		{"4-10d", 3, 10},
		{"11-30d", 10, 30},
		{"30d+", 30, 1e9},
	}
	counts := make([]int, len(bins))
	recalls := make([]int, len(bins))

	byItem := map[string][]store.ReviewEntry{}
	for _, r := range reviews {
		if r.ItemType.IsSRS() {
			byItem[r.ItemID] = append(byItem[r.ItemID], r)
		}
	}
	for _, list := range byItem {
		sort.SliceStable(list, func(i, j int) bool { return list[i].At.Before(list[j].At) })
		for i := 1; i < len(list); i++ {
			gap := list[i].At.Sub(list[i-1].At).Hours() / 24
			for bi, b := range bins {
				if gap >= b.minD && gap < b.maxD {
					counts[bi]++
					if list[i].Grade >= 2 {
						recalls[bi]++
					}
					break
				}
			}
		}
	}

	fmt.Fprintln(w, "\nretention curve (observed recall by gap since previous review):")
	any := false
	for i, b := range bins {
		if counts[i] == 0 {
			continue
		}
		any = true
		pct := float64(recalls[i]) / float64(counts[i]) * 100
		fmt.Fprintf(w, " %8s %3.0f%% %s (%d reviews)\n", b.label, pct, renderBar(pct), counts[i])
	}
	if !any {
		fmt.Fprintln(w, " (needs repeated reviews of the same items)")
	}
}

func renderBar(pct float64) string {
	filled := int(pct / 10)
	if filled > 10 {
		filled = 10
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
}
