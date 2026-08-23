package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/lock"
	"github.com/mohitpalsingh/jarvis/internal/metrics"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func storeLogCount(dataDir, name string) int {
	return store.NewLog(dataDir, name).Count()
}

func lockAcquire(dataDir string) (*lock.FileLock, error) {
	return lock.Acquire(dataDir)
}

func readLockPid(dataDir string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "state", ".lock"))
	if err != nil {
		return "?"
	}
	return strings.TrimSpace(string(raw))
}

func (a *App) Metrics(w io.Writer) error {
	var collectors []metrics.Collector
	if a.Cfg.CFHandle != "" {
		collectors = append(collectors, &metrics.Codeforces{Handle: a.Cfg.CFHandle})
	}
	if a.Cfg.GitHubUser != "" {
		collectors = append(collectors, &metrics.GitHub{User: a.Cfg.GitHubUser, Token: a.Cfg.GitHubToken})
	}
	if a.Cfg.LeetCodeUser != "" {
		collectors = append(collectors, &metrics.LeetCode{User: a.Cfg.LeetCodeUser, Session: a.Cfg.LeetCodeSession})
	}
	if len(collectors) == 0 {
		fmt.Fprintln(w, "no metric sources configured — add JARVIS_CF_HANDLE / JARVIS_GITHUB_USER / JARVIS_LEETCODE_USER to .env")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type result struct {
		idx   int
		snaps []metrics.Snapshot
		err   error
	}
	results := make([]result, len(collectors))
	var wg sync.WaitGroup
	for i, c := range collectors {
		wg.Add(1)
		go func(i int, c metrics.Collector) {
			defer wg.Done()
			snaps, err := c.Collect(ctx)
			results[i] = result{i, snaps, err}
		}(i, c)
	}
	wg.Wait()

	fmt.Fprintln(w, "METRICS")
	ok := 0
	for _, res := range results {
		if res.err != nil {
			fmt.Fprintf(w, " %-11s failed: %v\n", collectors[res.idx].Name(), res.err)
			continue
		}
		fmt.Fprintln(w, metrics.FormatSnapshots(res.snaps))
		ok++
	}
	a.journalSection("metrics", fmt.Sprintf("%d/%d sources ok at %s", ok, len(collectors), a.Now().Format("2006-01-02 15:04")))
	return nil
}

func (a *App) Doctor(w io.Writer) {
	checks := 0
	pass := func(name, detail string) {
		checks++
		fmt.Fprintf(w, " ✔ %s %s\n", name, detail)
	}
	fail := func(name, detail string) {
		checks++
		fmt.Fprintf(w, " ✗ %s %s\n", name, detail)
	}

	items := len(a.Store.All())
	log := storeLogCount(a.Cfg.DataDir, "review-log.jsonl")
	events := storeLogCount(a.Cfg.DataDir, "events.jsonl")

	if items > 0 {
		pass("store", fmt.Sprintf("%d items loaded", items))
	} else {
		fail("store", "empty — run 'seed'")
	}
	if log > 0 || events > 0 {
		pass("history", fmt.Sprintf("%d reviews · %d events", log, events))
	} else {
		pass("history", "empty (fresh install)")
	}
	if a.FileLock != nil && a.FileLock.Held() {
		pid := readLockPid(a.Cfg.DataDir)
		pass("lock", fmt.Sprintf("held by this process (pid %s)", pid))
	} else if l, err := lockAcquire(a.Cfg.DataDir); err == nil {
		l.Release()
		pass("lock", "writable, no contention")
	} else {
		fail("lock", err.Error())
	}
	if a.Mail != nil {
		pass("gmail", "configured for "+a.Cfg.GmailUser+" (unverified — run 'sync')")
	} else {
		fail("gmail", "not configured (.env: JARVIS_GMAIL_USER + JARVIS_GMAIL_APP_PASSWORD)")
	}
	sources := 0
	if a.Cfg.HasCodeforces() {
		sources++
	}
	if a.Cfg.HasGitHub() {
		sources++
	}
	if sources > 0 {
		pass("metrics", fmt.Sprintf("%d source(s) configured", sources))
	} else {
		fail("metrics", "none configured (JARVIS_CF_HANDLE etc.)")
	}
	if a.Cfg.HasAI() {
		pass("ai-plugin", a.Cfg.AIModel)
	} else {
		pass("ai-plugin", "not configured (optional; jarvis is fully functional without)")
	}
	domains := a.effectiveRetention()
	tuned := ""
	for d := range map[string]bool{"hunt": true, "math": true, "dsa": true, "work": true, "research": true} {
		if domains[d] != a.Cfg.Retention[d] {
			tuned += d + " "
		}
	}
	if tuned != "" {
		pass("retention", "tuned overrides active: "+tuned)
	} else {
		pass("retention", "defaults from .env")
	}
	fmt.Fprintf(w, "\n%d checks\n", checks)
}
