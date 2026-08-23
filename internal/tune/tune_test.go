package tune

import (
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

func mkEntry(domain string, grade int, typ engine.ItemType) store.ReviewEntry {
	return store.ReviewEntry{
		At: time.Now(), ItemID: "x", ItemType: typ, Domain: domain,
		Title: "t", Grade: grade, Stability: 5, Due: time.Now().Add(24 * time.Hour),
	}
}

func TestRecommendationDirection(t *testing.T) {
	current := map[string]float64{"math": 0.90}
	var entries []store.ReviewEntry

	for i := 0; i < 30; i++ {
		g := 3
		if i%3 == 0 {
			g = 1
		}
		entries = append(entries, mkEntry("math", g, engine.TypeRecall))
	}
	res := Analyze(entries, current)[0]
	if res.Recommended <= res.Current {
		t.Errorf("33%% fail vs 90%% target should raise retention: %+v", res)
	}
	if !contains(res.Reason, "below") {
		t.Errorf("reason = %q", res.Reason)
	}
}

func TestHighRecallRelaxes(t *testing.T) {
	var entries []store.ReviewEntry
	for i := 0; i < 25; i++ {
		entries = append(entries, mkEntry("dsa", 3, engine.TypeRedo))
	}
	res := Analyze(entries, map[string]float64{"dsa": 0.85})[0]
	if res.Recommended >= res.Current {
		t.Errorf("0%% fail rate should relax schedule: %+v", res)
	}
}

func TestTooFewReviewsSkipped(t *testing.T) {
	res := Analyze([]store.ReviewEntry{mkEntry("math", 1, engine.TypeRecall)}, nil)[0]
	if res.Skipped == "" || res.Recommended != res.Current {
		t.Errorf("expected skip with unchanged value: %+v", res)
	}
}

func TestBoundsRespected(t *testing.T) {
	var entries []store.ReviewEntry
	for i := 0; i < 40; i++ {
		entries = append(entries, mkEntry("hunt", 1, engine.TypeRecall))
	}
	res := Analyze(entries, map[string]float64{"hunt": 0.96})[0]
	if res.Recommended > CeilRetention {
		t.Errorf("recommended %.2f exceeds ceiling", res.Recommended)
	}

	entries = nil
	for i := 0; i < 40; i++ {
		entries = append(entries, mkEntry("work", 4, engine.TypeRedo))
	}
	res = Analyze(entries, map[string]float64{"work": 0.72})[0]
	if res.Recommended < FloorRetention {
		t.Errorf("recommended %.2f below floor", res.Recommended)
	}
}

func TestActionItemsExcludedFromStats(t *testing.T) {
	var entries []store.ReviewEntry
	for i := 0; i < 30; i++ {
		entries = append(entries, mkEntry("math", 1, engine.TypeSLA))
	}
	results := Analyze(entries, nil)
	if len(results) != 0 {
		t.Errorf("sla entries must not feed srs tuning, got %d domains", len(results))
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
