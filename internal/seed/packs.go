package seed

import (
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// faangDsaSpecs: generic FAANG-DSA goal pack — re-solve drills across the
// high-frequency interview patterns plus a sprint cadence.
func faangDsaSpecs(now time.Time) []spec {
	in := func(days int) func(*engine.Item) {
		return func(i *engine.Item) {
			d := now.AddDate(0, 0, days)
			i.TargetDate = &d
		}
	}
	return []spec{
		{typ: engine.TypeRedo, domain: "dsa", title: "Trie: implement from blank file", body: "LC 208 pattern. Insert/search/prefix. Edge: empty string.", est: 25},
		{typ: engine.TypeRedo, domain: "dsa", title: "Trie: maximum XOR pair", body: "LC 421 pattern — bit-greedy descent.", est: 30, tags: []string{"tries"}},
		{typ: engine.TypeRedo, domain: "dsa", title: "DP: 0/1 knapsack from memory", body: "Bottom-up 2D → space-optimized 1D.", est: 30, tags: []string{"dp"}},
		{typ: engine.TypeRedo, domain: "dsa", title: "DP: longest increasing subsequence", body: "O(n²) then patience-sorting O(n log n).", est: 30, tags: []string{"dp"}},
		{typ: engine.TypeRedo, domain: "dsa", title: "Graph: BFS shortest path template", body: "Adjacency + queue + visited-on-enqueue + levels.", est: 20, tags: []string{"graphs"}},
		{typ: engine.TypeRedo, domain: "dsa", title: "Graph: union-find with path compression", body: "Both optimizations; count components.", est: 25, tags: []string{"graphs"}},
		{typ: engine.TypeRedo, domain: "dsa", title: "Binary search: rotated sorted array", body: "LC 33 pattern — decide which half is sorted.", est: 20},
		{typ: engine.TypeRedo, domain: "dsa", title: "Sliding window: longest substring w/o repeats", body: "LC 3 — shrink/expand discipline.", est: 20},
		{typ: engine.TypeRecall, domain: "dsa", title: "Complexity: amortized vs worst case", body: "Dynamic array doubling; why append is O(1) amortized.", est: 10},
		{typ: engine.TypeMilestone, domain: "research", title: "Mock loop complete — 2 DSA rounds timed", body: "Full timed sessions, debrief written after each round.", est: 180,
			apply: in(21)},
		{typ: engine.TypeCadence, domain: "research", title: "Daily drill cadence", body: "One timed redo per day keeps decay flat.", est: 30, tags: []string{"floor"},
			apply: func(i *engine.Item) { i.PeriodDays = 1 }},
	}
}

// systemsSpecs: HLD/LLD mastery pack — design re-drills and writing reps.
func systemsSpecs(now time.Time) []spec {
	in := func(days int) func(*engine.Item) {
		return func(i *engine.Item) {
			d := now.AddDate(0, 0, days)
			i.TargetDate = &d
		}
	}
	return []spec{
		{typ: engine.TypeRedo, domain: "research", title: "HLD sketch: URL shortener under load", body: "Read/write split, id generation, caching tiers, analytics firehose.", est: 35, tags: []string{"hld"}},
		{typ: engine.TypeRedo, domain: "research", title: "HLD sketch: rate limiter at scale", body: "Token bucket vs sliding window; Redis-backed; fail-open vs fail-closed.", est: 35, tags: []string{"hld"}},
		{typ: engine.TypeRedo, domain: "research", title: "HLD sketch: notification fan-out", body: "Multi-channel delivery, dedup windows, priority queues, backpressure.", est: 40, tags: []string{"hld"}},
		{typ: engine.TypeRedo, domain: "work", title: "LLD: parking lot from blank file", body: "Factory + strategy slots; fee calculation pluggable.", est: 30, tags: []string{"lld"}},
		{typ: engine.TypeRedo, domain: "work", title: "LLD: expense splitter", body: "Observer + settlement minimization (greedy).", est: 35, tags: []string{"lld"}},
		{typ: engine.TypeRecall, domain: "research", title: "CAP in practice: what do you actually pick during a partition?", body: "CP vs AP per subsystem; latency is the third constraint people forget.", est: 10},
		{typ: engine.TypeRecall, domain: "research", title: "Idempotency keys: where do they live and who checks them?", body: "Client-generated, server-stored, checked at write path before dedupe window expiry.", est: 10},
		{typ: engine.TypeCadence, domain: "research", title: "Weekly system-design writing rep", body: "One full HLD write-up per week — public or journal.", est: 90, tags: []string{"floor"},
			apply: func(i *engine.Item) { i.PeriodDays = 7 }},
		{typ: engine.TypeMilestone, domain: "research", title: "Design portfolio: 5 sketches written up", body: "Consistent template: requirements → estimates → API → data → failures.", est: 240,
			apply: in(30)},
	}
}
