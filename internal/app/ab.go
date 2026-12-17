package app

import (
	"fmt"
	"io"
	"sort"

	"github.com/mohitpalsingh/jarvis/internal/store"
)

// ABReport compares recall outcomes in interleaved sessions (multiple domains
// in one 2-hour sitting) vs blocked sessions (single domain) — computed from
// the review log's own structure, no new instrumentation required.
func (a *App) ABReport(w io.Writer) error {
	log := store.NewLog(a.Cfg.DataDir, "review-log.jsonl")
	entries, err := log.ReadReviews()
	if err != nil || len(entries) == 0 {
		fmt.Fprintln(w, "no grading history yet — A/B needs graded sessions")
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })

	type session struct {
		bucket  int64
		domains map[string]bool
		pass    int
		total   int
	}
	var sessions []*session
	var cur *session
	curBucket := int64(-1)
	for _, e := range entries {
		if !e.ItemType.IsSRS() {
			continue
		}
		key := e.At.Unix() / 7200
		if cur == nil || cur.bucket != key {
			cur = &session{bucket: key, domains: map[string]bool{}}
			sessions = append(sessions, cur)
			curBucket = key
		}
		_ = curBucket
		cur.domains[e.Domain] = true
		cur.total++
		if e.Grade >= 2 {
			cur.pass++
		}
	}

	var interPass, interTotal, blockPass, blockTotal int
	interN, blockN := 0, 0
	for _, s := range sessions {
		if s.total < 5 {
			continue
		}
		if len(s.domains) > 1 {
			interPass += s.pass
			interTotal += s.total
			interN++
		} else {
			blockPass += s.pass
			blockTotal += s.total
			blockN++
		}
	}

	fmt.Fprintln(w, "A/B: INTERLEAVED vs BLOCKED sessions (≥5 reviews each)")
	if interN == 0 || blockN == 0 {
		fmt.Fprintf(w, " not enough mixed data yet — %d interleaved · %d blocked\n", interN, blockN)
		fmt.Fprintln(w, " v0.7+ queues are always interleaved, so the interleaved side fills automatically")
		return nil
	}
	ip := float64(interPass) / float64(interTotal) * 100
	bp := float64(blockPass) / float64(blockTotal) * 100
	delta := ip - bp
	fmt.Fprintf(w, " interleaved: %.0f%% recall · %d sessions · %d reviews\n", ip, interN, interTotal)
	fmt.Fprintf(w, " blocked:     %.0f%% recall · %d sessions · %d reviews\n", bp, blockN, blockTotal)
	switch {
	case delta > 3:
		fmt.Fprintf(w, " → interleaving is WORKING for you (+%.0f%%) — keep it on\n", delta)
	case delta < -3:
		fmt.Fprintf(w, " → blocking outperformed by %.0f%%. For brand-new patterns, same-domain days still make sense\n", -delta)
	default:
		fmt.Fprintf(w, " → roughly equal (Δ%.0f%%) — sample still small\n", delta)
	}
	a.journalSection("ab-report", fmt.Sprintf("interleaved %.0f%% vs blocked %.0f%%", ip, bp))
	return nil
}
