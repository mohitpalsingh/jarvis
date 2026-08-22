package optimize

import (
	"math"
	"math/rand"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"
)

// genSequences samples outcomes from the forgetting curve under `truth`
// weights, producing data whose optimal model is close to truth, not default.
func genSequences(t *testing.T, truth fsrs.Weights, nItems int, rng *rand.Rand) []ItemReviews {
	t.Helper()
	p := fsrs.DefaultParam()
	p.W = truth

	items := make([]ItemReviews, 0, nItems)
	base := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	for i := 0; i < nItems; i++ {
		card := fsrs.NewCard()
		var steps []ReviewStep
		at := base.Add(time.Duration(rng.Intn(72)) * time.Hour)
		nReviews := 4 + rng.Intn(5)
		for j := 0; j < nReviews; j++ {
			if card.Reps > 0 && !card.LastReview.IsZero() {
				elapsed := at.Sub(card.LastReview).Hours() / 24
				r := retrievability(elapsed, card.Stability)
				grade := 3
				if rng.Float64() > r {
					grade = 1
				} else if rng.Float64() < 0.15 {
					grade = 2
				}
				steps = append(steps, ReviewStep{At: at, Grade: grade})
			} else {
				steps = append(steps, ReviewStep{At: at, Grade: 3})
			}
			info := p.Repeat(card, at)
			card = info[fsrs.Rating(steps[len(steps)-1].Grade)].Card
			at = at.Add(time.Duration(1+rng.Intn(30)) * 24 * time.Hour)
		}
		if len(steps) >= 3 {
			items = append(items, ItemReviews{ID: "item", Steps: steps})
		}
	}
	return items
}

func TestLossScoresAndBounds(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	items := genSequences(t, fsrs.DefaultWeights(), 30, rng)

	loss, n := Loss(items, fsrs.DefaultWeights(), 0.9)
	if n == 0 || math.IsNaN(loss) || loss <= 0 || loss > 2 {
		t.Fatalf("loss=%f n=%d", loss, n)
	}
}

func TestOptimizerReducesLossOnBiasedData(t *testing.T) {
	truth := fsrs.DefaultWeights()
	for k := range truth {
		truth[k] = math.Max(0.05, truth[k]*1.6)
	}
	rng := rand.New(rand.NewSource(7))
	train := genSequences(t, truth, 120, rng)

	initialLoss, _ := Loss(train, fsrs.DefaultWeights(), 0.85)
	res, err := Optimize(train, 0.85, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.FinalLoss >= initialLoss*0.98 {
		t.Errorf("optimizer failed to reduce loss: initial=%.4f final=%.4f", initialLoss, res.FinalLoss)
	}
	if res.ScoredPoints < MinPoints {
		t.Errorf("points = %d", res.ScoredPoints)
	}
}

func TestMinDataGuardrail(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	small := genSequences(t, fsrs.DefaultWeights(), 10, rng)
	if _, err := Optimize(small, 0.9, nil); err == nil {
		t.Fatal("expected not-enough-data error")
	}
}

func TestWeightClampingStaysInBounds(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	items := genSequences(t, fsrs.DefaultWeights(), 100, rng)
	res, err := Optimize(items, 0.9, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, w := range res.Weights {
		lo, hi := weightBounds[k][0], weightBounds[k][1]
		if w < lo-1e-9 || w > hi+1e-9 {
			t.Errorf("w[%d]=%.3f out of [%g,%g]", k, w, lo, hi)
		}
	}
}
