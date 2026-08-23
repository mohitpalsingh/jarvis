package app

import (
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/store"
	syncpkg "github.com/mohitpalsingh/jarvis/internal/sync"
)

func TestFunnelAnalyticsTrendsAndLatency(t *testing.T) {
	a := newTestApp(t)
	now := a.Now()
	log := store.NewLog(a.Cfg.DataDir, "events.jsonl")

	applied := now.AddDate(0, 0, -20)
	humanAt := now.AddDate(0, 0, -12)
	rejectAt := now.AddDate(0, 0, -5)

	a.Pipeline.Apply("interview_invite", "Databricks", "SWE", humanAt)
	a.Pipeline.Apply("ats_reject", "Cloudflare", "", rejectAt)

	apps, _ := a.Pipeline.Load()
	for i := range apps {
		switch apps[i].Company {
		case "Databricks":
			t := applied
			apps[i].Applied = &t
			s := humanAt
			apps[i].LastSignal = &s
		case "Cloudflare":
			t := applied
			apps[i].Applied = &t
			s := rejectAt
			apps[i].LastSignal = &s
		}
	}
	a.Pipeline.Save(apps)

	for _, e := range []store.Event{
		{At: humanAt, Kind: "interview_invite", Ref: "Databricks"},
		{At: rejectAt, Kind: "ats_reject", Ref: "Cloudflare"},
	} {
		log.Append(e)
	}

	var out strings.Builder
	if err := a.FunnelAnalytics(&out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"FUNNEL ANALYTICS",
		"2 tracked applications",
		"weekly movement",
		"50% human-advance",
		"warm channels: Databricks",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

func TestFunnelAnalyticsEmpty(t *testing.T) {
	a := newTestApp(t)
	var out strings.Builder
	if err := a.FunnelAnalytics(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "no classified pipeline events") {
		t.Errorf("empty state output: %s", out.String())
	}
	var _ = syncpkg.StatusOffer
	var _ = time.Now
}
