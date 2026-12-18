package ml

import (
	"reflect"
	"sort"
	"testing"
)

func TestKFoldPartitionsAndIsSeeded(t *testing.T) {
	folds := KFold(23, 5, 9)
	var all []int
	for _, f := range folds {
		all = append(all, f...)
	}
	sort.Ints(all)
	for i, v := range all {
		if v != i {
			t.Fatalf("folds are not a partition: %v", all)
		}
	}
	if !reflect.DeepEqual(folds, KFold(23, 5, 9)) || reflect.DeepEqual(folds, KFold(23, 5, 10)) {
		t.Error("the shuffle must depend on the seed only")
	}
}

func TestCrossValidateAndTune(t *testing.T) {
	x, y := Matrix(GenerateCohort(DefaultCohort(600, 21)), 100)
	auc, oof, err := CrossValidate(x, y, Options{LearningRate: 0.3, Epochs: 150, L2: 0.001}, 5, 1)
	if err != nil || auc < 0.7 || len(oof) != len(x) {
		t.Fatalf("cv: %v %v %d", auc, err, len(oof))
	}
	g := Grid{LearningRate: 0.3, Epochs: 150, L2: []float64{0, 0.01}}
	o1, a1, th1, err := Tune(x, y, g, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	o2, a2, th2, _ := Tune(x, y, g, 5, 1)
	if o1 != o2 || a1 != a2 || th1 != th2 {
		t.Error("tuning must be reproducible")
	}
	if th1 <= 0 || th1 >= 1 {
		t.Errorf("threshold %v", th1)
	}
	if _, _, err := CrossValidate(x[:3], y[:3], o1, 5, 1); err == nil {
		t.Error("too few rows must fail")
	}
	if _, _, _, err := Tune(x, y, Grid{LearningRate: 1, Epochs: 1}, 5, 1); err == nil {
		t.Error("an empty grid must fail")
	}
	if _, _, err := CrossValidate(x, y, Options{}, 5, 1); err == nil {
		t.Error("bad options must fail")
	}
	one := make([]int, len(x))
	if _, _, err := CrossValidate(x, one, o1, 5, 1); err == nil {
		t.Error("one class must fail")
	}
}

func TestEvaluateThinsTheCurve(t *testing.T) {
	var s []float64
	var l []int
	for i := 0; i < 300; i++ {
		s = append(s, float64(i)/300)
		l = append(l, i%2)
	}
	m, err := Evaluate(s, l, 0.5, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.ROC) != rocPoints || m.ROC[0] != (Point{0, 0}) || m.ROC[len(m.ROC)-1] != (Point{1, 1}) {
		t.Errorf("curve: %d points, ends %v %v", len(m.ROC), m.ROC[0], m.ROC[len(m.ROC)-1])
	}
	if m.N != 300 || m.Positives != 150 || m.AUCCI.Low > m.AUC || m.AUCCI.High < m.AUC {
		t.Errorf("metrics %+v", m)
	}
	if _, err := Evaluate(s, make([]int, 300), 0.5, 3); err == nil {
		t.Error("one class must fail")
	}
	short := []Point{{0, 0}, {1, 1}}
	if got := thin(short, 41); len(got) != 2 {
		t.Error("a short curve stays as it is")
	}
}

func TestArtifactRoundTripAndChecks(t *testing.T) {
	a := Artifact{
		Version: ArtifactVersion, Features: FeatureNames, Threshold: 0.4,
		Model: Model{
			Scaler:  Standardizer{Mean: make([]float64, 7), Std: []float64{1, 1, 1, 1, 1, 1, 1}},
			Weights: make([]float64, 7),
		},
	}
	b, err := a.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseArtifact(b)
	if err != nil || back.Threshold != 0.4 {
		t.Fatalf("round trip: %v %+v", err, back)
	}
	b2, _ := back.Marshal()
	if string(b) != string(b2) {
		t.Error("marshalling must be stable")
	}
	for name, bad := range map[string]func(Artifact) Artifact{
		"version":  func(a Artifact) Artifact { a.Version = 99; return a },
		"weights":  func(a Artifact) Artifact { a.Model.Weights = nil; return a },
		"features": func(a Artifact) Artifact { a.Features = append([]string{"x"}, FeatureNames[1:]...); return a },
	} {
		raw, _ := bad(a).Marshal()
		if _, err := ParseArtifact(raw); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if _, err := ParseArtifact([]byte("not json")); err == nil {
		t.Error("garbage must fail")
	}
}
