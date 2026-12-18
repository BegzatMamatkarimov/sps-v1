package ml

import (
	"errors"
	"math"
	"math/rand"
	"sort"
)

// Confusion is the 2×2 table at one threshold (positive = score >= threshold).
type Confusion struct {
	TP, FP, TN, FN int
}

// ConfusionAt counts the outcomes at the threshold.
func ConfusionAt(scores []float64, labels []int, threshold float64) Confusion {
	var c Confusion
	for i, s := range scores {
		switch pos := s >= threshold; {
		case pos && labels[i] == 1:
			c.TP++
		case pos:
			c.FP++
		case labels[i] == 1:
			c.FN++
		default:
			c.TN++
		}
	}
	return c
}

// Precision is TP/(TP+FP); 0 when nothing is predicted positive.
func (c Confusion) Precision() float64 { return ratio(c.TP, c.TP+c.FP) }

// Recall is TP/(TP+FN); 0 when there are no positives.
func (c Confusion) Recall() float64 { return ratio(c.TP, c.TP+c.FN) }

// F1 is the harmonic mean of precision and recall; 0 when both are 0.
func (c Confusion) F1() float64 {
	p, r := c.Precision(), c.Recall()
	if p+r == 0 {
		return 0
	}
	return 2 * p * r / (p + r)
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// Point is a point of the ROC curve.
type Point struct {
	FPR float64 `json:"fpr"`
	TPR float64 `json:"tpr"`
}

// ROC returns the curve (from (0,0) to (1,1), one point per distinct score) and its area. Ties are handled by
// moving over all equal scores at once, so the area is the exact rank statistic.
func ROC(scores []float64, labels []int) ([]Point, float64, error) {
	pos, neg := countClasses(labels)
	if pos == 0 || neg == 0 {
		return nil, 0, errors.New("ml: both classes are needed")
	}
	idx := order(scores)
	pts := []Point{{0, 0}}
	var tp, fp int
	var auc float64
	for k := 0; k < len(idx); {
		j := k
		for j < len(idx) && scores[idx[j]] == scores[idx[k]] {
			if labels[idx[j]] == 1 {
				tp++
			} else {
				fp++
			}
			j++
		}
		p := Point{FPR: float64(fp) / float64(neg), TPR: float64(tp) / float64(pos)}
		last := pts[len(pts)-1]
		auc += (p.FPR - last.FPR) * (p.TPR + last.TPR) / 2
		pts = append(pts, p)
		k = j
	}
	return pts, auc, nil
}

// AUC is the area under the ROC curve.
func AUC(scores []float64, labels []int) (float64, error) {
	_, a, err := ROC(scores, labels)
	return a, err
}

// AveragePrecision is the area under the precision–recall curve as the step sum Σ (R_k − R_{k−1})·P_k.
func AveragePrecision(scores []float64, labels []int) (float64, error) {
	pos, neg := countClasses(labels)
	if pos == 0 || neg == 0 {
		return 0, errors.New("ml: both classes are needed")
	}
	idx := order(scores)
	var tp, fp int
	var ap, prevRecall float64
	for k := 0; k < len(idx); {
		j := k
		for j < len(idx) && scores[idx[j]] == scores[idx[k]] {
			if labels[idx[j]] == 1 {
				tp++
			} else {
				fp++
			}
			j++
		}
		recall := float64(tp) / float64(pos)
		ap += (recall - prevRecall) * float64(tp) / float64(tp+fp)
		prevRecall = recall
		k = j
	}
	return ap, nil
}

// Brier is the mean squared error of the probabilities.
func Brier(scores []float64, labels []int) float64 {
	if len(scores) == 0 {
		return 0
	}
	var s float64
	for i, p := range scores {
		d := p - float64(labels[i])
		s += d * d
	}
	return s / float64(len(scores))
}

// BestF1Threshold returns the threshold (one of the scores) with the highest F1; the smallest one on a tie.
func BestF1Threshold(scores []float64, labels []int) float64 {
	best, bestF1 := 0.5, -1.0
	cands := append([]float64(nil), scores...)
	sort.Float64s(cands)
	for _, t := range cands {
		if f := ConfusionAt(scores, labels, t).F1(); f > bestF1+1e-12 {
			best, bestF1 = t, f
		}
	}
	return best
}

// Interval is a percentile bootstrap confidence interval.
type Interval struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

// Bootstrap resamples the rows with replacement `rounds` times (seeded, so the result is reproducible) and
// returns the (1−alpha) percentile interval of the metric. A resample with one class only is skipped.
func Bootstrap(scores []float64, labels []int, metric func([]float64, []int) float64, rounds int, alpha float64, seed int64) (Interval, error) {
	n := len(scores)
	if n == 0 || rounds <= 0 || alpha <= 0 || alpha >= 1 {
		return Interval{}, errors.New("ml: invalid bootstrap arguments")
	}
	rng := rand.New(rand.NewSource(seed))
	vals := make([]float64, 0, rounds)
	s := make([]float64, n)
	l := make([]int, n)
	for r := 0; r < rounds; r++ {
		for i := 0; i < n; i++ {
			k := rng.Intn(n)
			s[i], l[i] = scores[k], labels[k]
		}
		if pos, neg := countClasses(l); pos == 0 || neg == 0 {
			continue
		}
		vals = append(vals, metric(s, l))
	}
	if len(vals) == 0 {
		return Interval{}, errors.New("ml: no usable resample")
	}
	sort.Float64s(vals)
	return Interval{Low: quantile(vals, alpha/2), High: quantile(vals, 1-alpha/2)}, nil
}

// quantile is the linear-interpolation quantile of a sorted slice.
func quantile(sorted []float64, q float64) float64 {
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

func countClasses(labels []int) (pos, neg int) {
	for _, l := range labels {
		if l == 1 {
			pos++
		} else {
			neg++
		}
	}
	return
}

// order returns the row indexes by descending score (stable, so equal scores keep their order).
func order(scores []float64) []int {
	idx := make([]int, len(scores))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return scores[idx[a]] > scores[idx[b]] })
	return idx
}
