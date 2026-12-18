package ml

import (
	"math"
	"reflect"
	"testing"
)

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestStandardizer(t *testing.T) {
	s, err := FitStandardizer([][]float64{{1, 5}, {3, 5}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, "mean", s.Mean[0], 2)
	near(t, "std", s.Std[0], 1)
	near(t, "constant feature keeps std 1", s.Std[1], 1)
	if got := s.Transform([]float64{3, 5}); got[0] != 1 || got[1] != 0 {
		t.Errorf("transform %v", got)
	}
	if got := s.TransformAll([][]float64{{1, 5}}); got[0][0] != -1 {
		t.Errorf("transform all %v", got)
	}
	if _, err := FitStandardizer(nil); err == nil {
		t.Error("empty data must fail")
	}
	if _, err := FitStandardizer([][]float64{{1}, {1, 2}}); err == nil {
		t.Error("ragged data must fail")
	}
}

func TestSigmoid(t *testing.T) {
	near(t, "0", Sigmoid(0), 0.5)
	near(t, "symmetry", Sigmoid(2)+Sigmoid(-2), 1)
	if v := Sigmoid(-800); v != 0 {
		t.Errorf("underflow: %v", v)
	}
	if v := Sigmoid(800); v != 1 {
		t.Errorf("overflow: %v", v)
	}
}

func separable() ([][]float64, []int) {
	var x [][]float64
	var y []int
	for i := 0; i < 20; i++ {
		x = append(x, []float64{float64(i), 7})
		if i >= 10 {
			y = append(y, 1)
		} else {
			y = append(y, 0)
		}
	}
	return x, y
}

func TestTrainLearnsAndIsDeterministic(t *testing.T) {
	x, y := separable()
	opt := Options{LearningRate: 0.5, Epochs: 400, L2: 0.001}
	m, err := Train(x, y, opt)
	if err != nil {
		t.Fatal(err)
	}
	m2, _ := Train(x, y, opt)
	if !reflect.DeepEqual(m, m2) {
		t.Error("training is not deterministic")
	}
	auc, _ := AUC(m.PredictAll(x), y)
	near(t, "auc on separable data", auc, 1)
	if m.Predict([]float64{2, 7}) > 0.2 || m.Predict([]float64{18, 7}) < 0.8 {
		t.Errorf("predictions %v %v", m.Predict([]float64{2, 7}), m.Predict([]float64{18, 7}))
	}
	if m.Weights[0] <= 0 || math.Abs(m.Weights[1]) > 1e-9 {
		t.Errorf("weights %v: the informative feature must be positive, the constant one zero", m.Weights)
	}
}

func TestL2ShrinksWeights(t *testing.T) {
	x, y := separable()
	weak, _ := Train(x, y, Options{LearningRate: 0.5, Epochs: 300, L2: 0})
	strong, _ := Train(x, y, Options{LearningRate: 0.5, Epochs: 300, L2: 0.5})
	if math.Abs(strong.Weights[0]) >= math.Abs(weak.Weights[0]) {
		t.Errorf("L2 must shrink: %v vs %v", strong.Weights[0], weak.Weights[0])
	}
}

func TestTrainRejectsBadInput(t *testing.T) {
	x, y := separable()
	for name, c := range map[string]struct {
		x   [][]float64
		y   []int
		opt Options
	}{
		"empty":        {nil, nil, Options{LearningRate: 1, Epochs: 1}},
		"length":       {x, y[:3], Options{LearningRate: 1, Epochs: 1}},
		"learningrate": {x, y, Options{Epochs: 1}},
		"epochs":       {x, y, Options{LearningRate: 1}},
		"l2":           {x, y, Options{LearningRate: 1, Epochs: 1, L2: -1}},
		"ragged":       {[][]float64{{1}, {1, 2}}, []int{0, 1}, Options{LearningRate: 1, Epochs: 1}},
	} {
		if _, err := Train(c.x, c.y, c.opt); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestContributionsExplainTheLogOdds(t *testing.T) {
	x, y := separable()
	m, _ := Train(x, y, Options{LearningRate: 0.5, Epochs: 100, L2: 0.01})
	row := []float64{15, 7}
	var sum float64
	for _, c := range m.Contributions(row) {
		sum += c
	}
	near(t, "sigmoid(sum+bias)", Sigmoid(sum+m.Bias), m.Predict(row))
}

var (
	exScores = []float64{0.1, 0.4, 0.35, 0.8}
	exLabels = []int{0, 0, 1, 1}
)

func TestROCAndAUC(t *testing.T) {
	pts, auc, err := ROC(exScores, exLabels)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "auc", auc, 0.75) // the textbook example
	if pts[0] != (Point{0, 0}) || pts[len(pts)-1] != (Point{1, 1}) {
		t.Errorf("curve ends %v %v", pts[0], pts[len(pts)-1])
	}
	a, _ := AUC([]float64{0.5, 0.5, 0.5, 0.5}, exLabels)
	near(t, "all ties give 0.5", a, 0.5)
	if _, _, err := ROC(exScores, []int{1, 1, 1, 1}); err == nil {
		t.Error("one class must fail")
	}
	if _, err := AUC(exScores, []int{0, 0, 0, 0}); err == nil {
		t.Error("one class must fail")
	}
}

func TestAveragePrecision(t *testing.T) {
	ap, err := AveragePrecision(exScores, exLabels)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "average precision", ap, 0.8333333333333333)
	if _, err := AveragePrecision(exScores, []int{1, 1, 1, 1}); err == nil {
		t.Error("one class must fail")
	}
}

func TestBrier(t *testing.T) {
	near(t, "brier", Brier([]float64{0.1, 0.9, 0.8, 0.3}, []int{0, 1, 1, 0}), 0.0375)
	if Brier(nil, nil) != 0 {
		t.Error("empty input")
	}
}

func TestConfusionAndDerivedMetrics(t *testing.T) {
	c := ConfusionAt(exScores, exLabels, 0.35)
	if c != (Confusion{TP: 2, FP: 1, TN: 1, FN: 0}) {
		t.Errorf("confusion %+v", c)
	}
	near(t, "precision", c.Precision(), 2.0/3)
	near(t, "recall", c.Recall(), 1)
	near(t, "f1", c.F1(), 0.8)
	none := ConfusionAt(exScores, exLabels, 2)
	if none.Precision() != 0 || none.Recall() != 0 || none.F1() != 0 {
		t.Errorf("nothing predicted: %+v", none)
	}
}

func TestBestF1Threshold(t *testing.T) {
	th := BestF1Threshold(exScores, exLabels)
	near(t, "threshold", th, 0.35)
}

func TestBootstrapIsSeededAndBracketsTheEstimate(t *testing.T) {
	var s []float64
	var l []int
	for i := 0; i < 60; i++ {
		s = append(s, float64(i)/60)
		if i%3 != 0 && i > 20 {
			l = append(l, 1)
		} else {
			l = append(l, 0)
		}
	}
	metric := func(a []float64, b []int) float64 { v, _ := AUC(a, b); return v }
	a, err := Bootstrap(s, l, metric, 200, 0.05, 7)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Bootstrap(s, l, metric, 200, 0.05, 7)
	if a != b {
		t.Error("same seed must give the same interval")
	}
	point, _ := AUC(s, l)
	if !(a.Low <= point && point <= a.High) || a.Low >= a.High {
		t.Errorf("interval %+v does not bracket %v", a, point)
	}
	for name, f := range map[string]func() error{
		"empty":  func() error { _, e := Bootstrap(nil, nil, metric, 10, 0.05, 1); return e },
		"rounds": func() error { _, e := Bootstrap(s, l, metric, 0, 0.05, 1); return e },
		"alpha":  func() error { _, e := Bootstrap(s, l, metric, 10, 1, 1); return e },
		"one class": func() error {
			_, e := Bootstrap([]float64{1, 2, 3}, []int{1, 1, 1}, metric, 10, 0.05, 1)
			return e
		},
	} {
		if f() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
