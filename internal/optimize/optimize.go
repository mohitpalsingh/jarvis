package optimize

import (
	"fmt"
	"math"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"
)

const (
	MinPoints        = 120
	MaxIterations    = 40
	LearningRate     = 0.04
	Epsilon          = 1e-4
	MinImprovement   = 0.995
	MaxPointsPerItem = 200
	MinElapsedDays   = 1.0 / 24.0
)

var WeightBounds = [][2]float64{
	{0.1, 20}, {0.1, 20}, {0.1, 20}, {0.1, 20},
	{1, 10}, {0.1, 5}, {0.1, 3}, {0, 0.5},
	{0.1, 5}, {0.01, 1}, {0.1, 5}, {0.1, 10},
	{0.001, 1}, {0.001, 1}, {0.01, 5}, {0, 1},
	{0.5, 10},
}

// ReviewStep is one graded review of an item at a point in time.
type ReviewStep struct {
	At    time.Time
	Grade int // 1..4 (again/hard/good/easy)
}

// ItemReviews is the chronological review history of a single item.
type ItemReviews struct {
	ID    string
	Steps []ReviewStep
}

const (
	dayDecay = -0.5
)

var dayFactor = math.Pow(0.9, 1/dayDecay) - 1

func retrievability(elapsedDays, stability float64) float64 {
	if stability <= 0 {
		return 1
	}
	r := math.Pow(1+dayFactor*elapsedDays/stability, dayDecay)
	if r > 1 {
		r = 1
	}
	return r
}

// LossWithInits is Loss with per-item initial stability overrides (from the
// E-step). A nil inits slice means every chain starts from a fresh card.
func LossWithInits(items []ItemReviews, inits []float64, w fsrs.Weights, retention float64) (float64, int) {
	p := fsrs.DefaultParam()
	p.RequestRetention = retention
	p.W = w

	var bce float64
	var n int
	for idx, item := range items {
		card := fsrs.NewCard()
		if inits != nil && inits[idx] > 0 {
			card.Stability = inits[idx]
		}
		for _, step := range item.Steps {
			if card.Reps > 0 && !card.LastReview.IsZero() {
				elapsed := step.At.Sub(card.LastReview).Hours() / 24
				if elapsed < MinElapsedDays {
					continue
				}
				r := retrievability(elapsed, card.Stability)
				y := 0.0
				if step.Grade >= 2 {
					y = 1
				}
				rc := math.Max(0.01, math.Min(0.99, r))
				bce += -(y*math.Log(rc) + (1-y)*math.Log(1-rc))
				n++
			}
			info := p.Repeat(card, step.At)
			card = info[fsrs.Rating(step.Grade)].Card
		}
	}
	if n == 0 {
		return 0, 0
	}
	return bce / float64(n), n
}

// Loss simulates every item's review chain under the candidate weights and
// returns mean binary cross-entropy of predicted recall vs actual outcome,
// plus the number of scored predictions.
func Loss(items []ItemReviews, w fsrs.Weights, retention float64) (float64, int) {
	return LossWithInits(items, nil, w, retention)
}

// estimateInitialStability re-derives each item's stability at its first
// logged review under current weights: a coarse-to-fine grid search over S0
// minimizing that item's own BCE. This is the E-step of the EM loop — it lets
// veteran items (logs beginning mid-history) contribute honest predictions
// instead of the new-card approximation.
func estimateInitialStability(items []ItemReviews, w fsrs.Weights, retention float64) []float64 {
	const (
		lo     = 0.1
		hi     = 365.0
		sweeps = 3
		steps  = 12
	)
	inits := make([]float64, len(items))
	for i, item := range items {
		bestS, bestLoss := 0.0, math.Inf(1)
		l, h := lo, hi
		for sweep := 0; sweep < sweeps; sweep++ {
			stepSize := (h - l) / steps
			for s := l; s <= h; s += stepSize {
				loss, _ := LossWithInits([]ItemReviews{item}, []float64{s}, w, retention)
				if loss < bestLoss {
					bestLoss, bestS = loss, s
				}
			}
			l = math.Max(lo, bestS-stepSize*2)
			h = math.Min(hi, bestS+stepSize*2)
		}
		inits[i] = bestS
	}
	return inits
}

type Result struct {
	Weights      fsrs.Weights
	InitialLoss  float64
	FinalLoss    float64
	ScoredPoints int
	Iterations   int
	Rounds       int // expectation-maximization rounds executed
}

// EMRounds bounds the expectation-maximization loop: after each fit, item
// chains are re-reconstructed under the fitted weights (E-step re-estimates
// each item's initial stability), then weights refit (M-step). This removes
// the veteran-card approximation for histories that start mid-life.
const EMRounds = 3

func clampWeight(v float64, bounds [2]float64) float64 {
	return math.Max(bounds[0], math.Min(bounds[1], v))
}

// Optimize fits the 17 FSRS weights to the observed review outcomes via an
// expectation-maximization loop of finite-difference gradient descent:
//
//	M-step: gradient descent on the weights under current per-item inits
//	E-step: re-reconstruct each item's initial stability under fitted weights
//
// It returns the best weights found; callers decide whether the improvement
// justifies persisting them. Each item's history is truncated to its most
// recent MaxPointsPerItem steps so runtime stays bounded no matter how long
// the logs grow.
func Optimize(items []ItemReviews, retention float64, progress func(done int)) (Result, error) {
	truncated := make([]ItemReviews, len(items))
	total := 0
	for i, it := range items {
		if len(it.Steps) > MaxPointsPerItem {
			it.Steps = it.Steps[len(it.Steps)-MaxPointsPerItem:]
		}
		truncated[i] = it
		total += len(it.Steps)
	}
	items = truncated
	if total < MinPoints {
		return Result{}, fmt.Errorf("need %d scored reviews, have %d", MinPoints, total)
	}

	// InitialLoss is always measured the honest way: default weights, fresh
	// cards — directly comparable across versions and against doctor checks.
	startLoss, _ := Loss(items, fsrs.DefaultWeights(), retention)
	best := Result{
		Weights:      fsrs.DefaultWeights(),
		InitialLoss:  startLoss,
		FinalLoss:    startLoss,
		ScoredPoints: total,
	}

	var inits []float64 // nil ⇒ fresh-card chains (round 0)
	w := fsrs.DefaultWeights()
	for round := 0; round < EMRounds; round++ {
		best.Rounds = round + 1

		// --- M-step ---
		roundBest := math.Inf(1)
		var roundW fsrs.Weights
		roundIters := 0
		lr := LearningRate
		for iter := 0; iter < MaxIterations; iter++ {
			if progress != nil {
				progress(iter)
			}
			grad := make([]float64, len(w))
			maxAbs := 0.0
			for k := range w {
				orig := w[k]
				step := Epsilon * math.Max(1, math.Abs(orig))
				w[k] = orig + step
				lp, _ := LossWithInits(items, inits, w, retention)
				w[k] = orig - step
				lm, _ := LossWithInits(items, inits, w, retention)
				w[k] = orig
				grad[k] = (lp - lm) / (2 * step)
				if math.Abs(grad[k]) > maxAbs {
					maxAbs = math.Abs(grad[k])
				}
			}
			if maxAbs < 1e-9 {
				break
			}
			for k := range w {
				w[k] = clampWeight(w[k]-lr*grad[k]/maxAbs, WeightBounds[k])
			}
			newLoss, _ := LossWithInits(items, inits, w, retention)
			if newLoss < roundBest {
				roundBest = newLoss
				roundW = w
				roundIters = iter + 1
			}
			if newLoss >= startLoss*MinImprovement && iter > 5 {
				break
			}
			lr *= 0.93
		}
		best.Iterations += roundIters
		if roundBest < best.FinalLoss {
			best.FinalLoss = roundBest
			best.Weights = roundW
			w = roundW
		} else {
			// M-step cannot improve the incumbent — EM has converged.
			break
		}

		// --- E-step (skip on the last round; nothing would consume it) ---
		if round == EMRounds-1 {
			break
		}
		nextInits := estimateInitialStability(items, best.Weights, retention)
		emLoss, _ := LossWithInits(items, nextInits, best.Weights, retention)
		if emLoss >= best.FinalLoss*MinImprovement {
			break // reconstruction bought nothing meaningful
		}
		inits = nextInits
		w = best.Weights
	}
	return best, nil
}
