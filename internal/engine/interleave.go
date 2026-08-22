package engine

import "sort"

// Interleave reorders queue entries so domains alternate (math, dsa, math…)
// while preserving risk order within each domain — interleaved practice beats
// blocked practice for retention.
func Interleave(entries []QueueEntry) []QueueEntry {
	if len(entries) < 3 {
		return entries
	}
	byDomain := map[string][]QueueEntry{}
	var order []string
	for _, e := range entries {
		if _, seen := byDomain[e.Item.Domain]; !seen {
			order = append(order, e.Item.Domain)
		}
		byDomain[e.Item.Domain] = append(byDomain[e.Item.Domain], e)
	}
	sort.SliceStable(order, func(i, j int) bool {
		return len(byDomain[order[i]]) > len(byDomain[order[j]])
	})
	out := make([]QueueEntry, 0, len(entries))
	for {
		progressed := false
		for _, d := range order {
			if len(byDomain[d]) > 0 {
				out = append(out, byDomain[d][0])
				byDomain[d] = byDomain[d][1:]
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	return out
}
