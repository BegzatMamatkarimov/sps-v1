package ml

import (
	"errors"
	"math/rand"
)

// Grid is the hyperparameter search space. Learning rate and epochs are fixed; the ridge strength is chosen.
type Grid struct {
	LearningRate float64
	Epochs       int
	L2           []float64
}

// DefaultGrid is the search space of `api ml-train`.
func DefaultGrid() Grid {
	return Grid{LearningRate: 0.3, Epochs: 400, L2: []float64{0, 0.0005, 0.005, 0.05}}
}

// KFold splits the row indexes into k folds after a seeded shuffle: the same seed gives the same folds.
func KFold(n, k int, seed int64) [][]int {
	idx := rand.New(rand.NewSource(seed)).Perm(n)
	folds := make([][]int, k)
	for i, v := range idx {
		folds[i%k] = append(folds[i%k], v)
	}
	return folds
}

// CrossValidate trains k models, each on k−1 folds, and returns the mean AUC of the held-out folds and the
// out-of-fold probability of every row (every row is predicted by a model that did not see it).
func CrossValidate(x [][]float64, y []int, opt Options, k int, seed int64) (float64, []float64, error) {
	if k < 2 || len(x) < k {
		return 0, nil, errors.New("ml: not enough rows for cross-validation")
	}
	oof := make([]float64, len(x))
	var sum float64
	for _, hold := range KFold(len(x), k, seed) {
		held := make(map[int]bool, len(hold))
		for _, i := range hold {
			held[i] = true
		}
		var tx [][]float64
		var ty []int
		for i := range x {
			if !held[i] {
				tx, ty = append(tx, x[i]), append(ty, y[i])
			}
		}
		m, err := Train(tx, ty, opt)
		if err != nil {
			return 0, nil, err
		}
		var hs []float64
		var hl []int
		for _, i := range hold {
			oof[i] = m.Predict(x[i])
			hs, hl = append(hs, oof[i]), append(hl, y[i])
		}
		auc, err := AUC(hs, hl)
		if err != nil {
			return 0, nil, err
		}
		sum += auc
	}
	return sum / float64(k), oof, nil
}

// Tune picks the ridge strength with the best cross-validated AUC (the first one on a tie, so the choice is
// stable), then the F1-optimal threshold on the out-of-fold probabilities of that setting. Only the training
// rows are used.
func Tune(x [][]float64, y []int, g Grid, k int, seed int64) (Options, float64, float64, error) {
	var best Options
	bestAUC := -1.0
	var bestOOF []float64
	for _, l2 := range g.L2 {
		opt := Options{LearningRate: g.LearningRate, Epochs: g.Epochs, L2: l2}
		auc, oof, err := CrossValidate(x, y, opt, k, seed)
		if err != nil {
			return Options{}, 0, 0, err
		}
		if auc > bestAUC+1e-12 {
			best, bestAUC, bestOOF = opt, auc, oof
		}
	}
	if bestOOF == nil {
		return Options{}, 0, 0, errors.New("ml: empty grid")
	}
	return best, bestAUC, BestF1Threshold(bestOOF, y), nil
}

// rocPoints is the number of points kept for charts.
const rocPoints = 41

// Evaluate scores a set of probabilities against the labels at the threshold. The ROC curve is thinned to a
// fixed number of points so it stays small in JSON; the AUC interval is a seeded bootstrap.
func Evaluate(scores []float64, labels []int, threshold float64, seed int64) (Metrics, error) {
	roc, auc, err := ROC(scores, labels)
	if err != nil {
		return Metrics{}, err
	}
	ap, err := AveragePrecision(scores, labels)
	if err != nil {
		return Metrics{}, err
	}
	ci, err := Bootstrap(scores, labels, func(s []float64, l []int) float64 { a, _ := AUC(s, l); return a }, 500, 0.05, seed)
	if err != nil {
		return Metrics{}, err
	}
	c := ConfusionAt(scores, labels, threshold)
	pos, _ := countClasses(labels)
	brier := Brier(scores, labels)
	return Metrics{
		N: len(scores), Positives: pos, AUC: auc, AUCCI: ci, PRAUC: ap, Brier: &brier,
		Threshold: threshold, Precision: c.Precision(), Recall: c.Recall(), F1: c.F1(), Confusion: c,
		ROC: thin(roc, rocPoints),
	}, nil
}

// thin keeps about n evenly spaced points of a curve, always including both ends.
func thin(pts []Point, n int) []Point {
	if len(pts) <= n {
		return pts
	}
	out := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, pts[i*(len(pts)-1)/(n-1)])
	}
	return out
}
