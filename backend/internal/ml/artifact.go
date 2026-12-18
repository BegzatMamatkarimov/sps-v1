package ml

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

// ArtifactVersion changes when the layout of model.json changes.
const ArtifactVersion = 1

// Metrics is the evaluation of one scorer on one set of rows.
type Metrics struct {
	N         int       `json:"n"`
	Positives int       `json:"positives"`
	AUC       float64   `json:"auc"`
	AUCCI     Interval  `json:"aucCi"`
	PRAUC     float64   `json:"prAuc"`
	Brier     *float64  `json:"brier,omitempty"` // nil for the rules: an integer score is not a probability
	Threshold float64   `json:"threshold"`
	Precision float64   `json:"precision"`
	Recall    float64   `json:"recall"`
	F1        float64   `json:"f1"`
	Confusion Confusion `json:"confusion"`
	ROC       []Point   `json:"roc"`
}

// DataDescription says where the numbers come from, for the dean's page and the thesis.
type DataDescription struct {
	Source       string       `json:"source"` // "synthetic": the model never saw real students
	TrainSeed    int64        `json:"trainSeed"`
	TestSeed     int64        `json:"testSeed"`
	TrainN       int          `json:"trainN"`
	TestN        int          `json:"testN"`
	PositiveRate float64      `json:"positiveRate"` // share of positive labels in the training cohort
	Cohort       CohortParams `json:"cohort"`
}

// Artifact is the trained model plus everything the dean's page shows about it. It is written by
// `api ml-train` and embedded in the binary as model.json.
type Artifact struct {
	Version   int             `json:"version"`
	Features  []string        `json:"features"`
	Model     Model           `json:"model"`
	Threshold float64         `json:"threshold"` // chosen by cross-validation on the training cohort only
	Options   Options         `json:"options"`
	CVAUC     float64         `json:"cvAuc"`
	Data      DataDescription `json:"data"`
	Test      Metrics         `json:"test"`     // the model on an independent synthetic test cohort
	Baseline  Metrics         `json:"baseline"` // the rules on the same rows
}

//go:embed model.json
var embedded []byte

// Embedded loads the artifact compiled into the binary.
func Embedded() (Artifact, error) { return ParseArtifact(embedded) }

// ParseArtifact decodes and checks an artifact.
func ParseArtifact(b []byte) (Artifact, error) {
	var a Artifact
	if err := json.Unmarshal(b, &a); err != nil {
		return Artifact{}, fmt.Errorf("ml: model.json: %w", err)
	}
	if a.Version != ArtifactVersion {
		return Artifact{}, fmt.Errorf("ml: model.json version %d, want %d", a.Version, ArtifactVersion)
	}
	if len(a.Features) != len(FeatureNames) || len(a.Model.Weights) != len(FeatureNames) ||
		len(a.Model.Scaler.Mean) != len(FeatureNames) || len(a.Model.Scaler.Std) != len(FeatureNames) {
		return Artifact{}, errors.New("ml: model.json does not match the feature list")
	}
	for i, n := range a.Features {
		if n != FeatureNames[i] {
			return Artifact{}, fmt.Errorf("ml: model.json feature %d is %q, want %q", i, n, FeatureNames[i])
		}
	}
	return a, nil
}

// Marshal renders the artifact deterministically (stable key order, two-space indent, trailing newline).
func (a Artifact) Marshal() ([]byte, error) {
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
