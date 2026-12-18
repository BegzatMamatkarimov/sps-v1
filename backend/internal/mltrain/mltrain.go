// Package mltrain trains the risk model offline (`api ml-train`): it draws the synthetic cohorts, tunes the
// model by cross-validation, evaluates it once on an independent test cohort and writes the artifact. It is the
// only place that joins the pure ml package with the rules (domain) and the database.
package mltrain

import (
	"fmt"

	"sps/internal/domain"
	"sps/internal/ml"
	"sps/internal/seed"
)

// The seeds and sizes of the experiment. They are constants of the artifact: retraining with the same code
// reproduces model.json byte for byte.
const (
	TrainSeed = 20260101
	TestSeed  = 20260202
	TrainN    = 6000
	TestN     = 3000
	CVFolds   = 5
	cvSeed    = 17
	bootSeed  = 29
)

// Build trains and evaluates on synthetic data only. The result does not depend on the database or the date.
func Build() (ml.Artifact, error) {
	trainParams := ml.DefaultCohort(TrainN, TrainSeed)
	testParams := ml.DefaultCohort(TestN, TestSeed)
	train := ml.GenerateCohort(trainParams)
	test := ml.GenerateCohort(testParams)
	x, y := ml.Matrix(train, trainParams.PointsCap)

	opt, cvAUC, threshold, err := ml.Tune(x, y, ml.DefaultGrid(), CVFolds, cvSeed)
	if err != nil {
		return ml.Artifact{}, fmt.Errorf("tune: %w", err)
	}
	model, err := ml.Train(x, y, opt)
	if err != nil {
		return ml.Artifact{}, fmt.Errorf("train: %w", err)
	}

	tx, ty := ml.Matrix(test, testParams.PointsCap)
	testMetrics, err := ml.Evaluate(model.PredictAll(tx), ty, threshold, bootSeed)
	if err != nil {
		return ml.Artifact{}, fmt.Errorf("evaluate: %w", err)
	}
	rules, err := seed.DefaultRiskParams()
	if err != nil {
		return ml.Artifact{}, err
	}
	baseline, err := ml.Evaluate(RulesScores(tx, rules), ty, RulesThreshold, bootSeed)
	if err != nil {
		return ml.Artifact{}, fmt.Errorf("baseline: %w", err)
	}

	baseline.Brier = nil // not a probability
	var pos int
	for _, l := range y {
		pos += l
	}
	return ml.Artifact{
		Version: ml.ArtifactVersion, Features: ml.FeatureNames, Model: model, Threshold: threshold,
		Options: opt, CVAUC: cvAUC,
		Data: ml.DataDescription{
			Source: "synthetic", TrainSeed: TrainSeed, TestSeed: TestSeed, TrainN: TrainN, TestN: TestN,
			PositiveRate: float64(pos) / float64(len(y)), Cohort: trainParams,
		},
		Test: testMetrics, Baseline: baseline,
	}, nil
}

// RulesThreshold is the score at which the rules call a student at risk (level MEDIUM or higher).
const RulesThreshold = 2

// RulesScores applies the rules (domain.AssessRisk) to feature rows: cumulative GPA, attendance so far and the
// number of earlier debts are exactly the inputs the rules use. The score is the rules' integer score.
func RulesScores(x [][]float64, p domain.RiskParams) []float64 {
	out := make([]float64, len(x))
	for i, f := range x {
		gpa, att := f[0], f[2]
		debts := make([]string, int(f[3]))
		out[i] = float64(domain.AssessRisk(&gpa, &att, debts, p).Score)
	}
	return out
}
