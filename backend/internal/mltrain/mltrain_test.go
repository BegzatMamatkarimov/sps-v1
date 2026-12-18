package mltrain

import (
	"context"
	"math"
	"strings"
	"testing"

	"sps/internal/domain"
	"sps/internal/ml"
	"sps/internal/seed"
	"sps/internal/testutil"
)

func TestBuildIsReproducible(t *testing.T) {
	a, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Build()
	ja, _ := a.Marshal()
	jb, _ := b.Marshal()
	if string(ja) != string(jb) {
		t.Fatal("two trainings in one process differ")
	}
	if a.Test.AUC < 0.85 || a.Test.AUC <= a.Baseline.AUC {
		t.Errorf("the model must beat the rules on the synthetic test: %.3f vs %.3f", a.Test.AUC, a.Baseline.AUC)
	}
	if a.Data.Source != "synthetic" || a.Test.N != TestN || a.Data.TrainN != TrainN {
		t.Errorf("data description %+v", a.Data)
	}
}

// The committed model.json is what `api ml-train` produces. Floating-point details (fused multiply-add on
// arm64) may change the last digits on another architecture, so the check is numeric with a tolerance.
func TestEmbeddedModelMatchesTraining(t *testing.T) {
	built, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ml.Embedded()
	if err != nil {
		t.Fatalf("model.json: %v (run `make ml-train`)", err)
	}
	near := func(name string, x, y float64) {
		if math.Abs(x-y) > 1e-6 {
			t.Errorf("%s: embedded %v, retrained %v (run `make ml-train`)", name, x, y)
		}
	}
	near("threshold", got.Threshold, built.Threshold)
	near("bias", got.Model.Bias, built.Model.Bias)
	near("test auc", got.Test.AUC, built.Test.AUC)
	for i := range built.Model.Weights {
		near("weight "+built.Features[i], got.Model.Weights[i], built.Model.Weights[i])
	}
}

func TestRulesScoresUseTheRules(t *testing.T) {
	p := domain.RiskParams{GPALow: 2, AttLow: 70, AttWarn: 80, DebtBelow: 50}
	x := [][]float64{
		{3.0, 0, 90, 0, 80, 0, 0}, // fine: 0
		{1.5, 0, 90, 0, 80, 0, 0}, // low GPA: 2
		{3.0, 0, 75, 1, 80, 0, 0}, // attendance warning 1 + one debt 2: 3
		{1.5, 0, 60, 1, 80, 0, 0}, // 2 + 2 + 2: 6
	}
	got := RulesScores(x, p)
	for i, want := range []float64{0, 2, 3, 6} {
		if got[i] != want {
			t.Errorf("row %d: %v, want %v", i, got[i], want)
		}
	}
}

func TestReportMentionsTheHonestLimits(t *testing.T) {
	a, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	r := Report(a, nil)
	for _, want := range []string{"синтетическ", "независимой", "Правила", "кросс-валидацией", "без `--demo`"} {
		if !strings.Contains(r, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	d := Demo{Semester: "Autumn", Note: "в выборке (n = 60) только один класс исхода, метрики не определены"}
	if !strings.Contains(Report(a, &d), "только один класс") {
		t.Error("a demo note must be printed")
	}
}

func TestEvaluateDemoOnTheSeededDatabase(t *testing.T) {
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	art, err := ml.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	d, err := EvaluateDemo(context.Background(), app.DB, art)
	if err != nil {
		t.Fatal(err)
	}
	if d.N != 60 {
		t.Fatalf("the previous semester has 60 students, got %d (note: %q)", d.N, d.Note)
	}
	if d.Note == "" && (d.ML.AUC <= 0 || d.ML.AUC > 1 || d.Rules.N != 60) {
		t.Errorf("metrics %+v", d)
	}
	if !strings.Contains(Report(art, &d), "Прошлый семестр демо-базы") && d.Note == "" {
		t.Error("the demo table must be in the report")
	}
}

func TestEvaluateDemoWithoutFinishedSemester(t *testing.T) {
	app := testutil.NewApp(t)
	app.Truncate(t, "users", "semesters", "faculties", "subjects")
	art, _ := ml.Embedded()
	d, err := EvaluateDemo(context.Background(), app.DB, art)
	if err != nil || d.Note == "" {
		t.Fatalf("an empty database gives a note: %+v %v", d, err)
	}
}
