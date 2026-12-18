package service

import (
	"context"
	"fmt"
	"sync"

	"sps/internal/domain"
	"sps/internal/ml"
)

var (
	modelOnce sync.Once
	modelArt  ml.Artifact
	modelErr  error
)

// RiskModel returns the trained model compiled into the binary (parsed once).
func RiskModel() (ml.Artifact, error) {
	modelOnce.Do(func() { modelArt, modelErr = ml.Embedded() })
	return modelArt, modelErr
}

// mlLevel maps a probability to a level by the dean's cut-offs (risk_ml).
func mlLevel(p, medium, high float64) domain.RiskLevel {
	switch {
	case p >= high:
		return domain.RiskHigh
	case p >= medium:
		return domain.RiskMedium
	}
	return domain.RiskLow
}

// mlResult is the model's answer for one student.
type mlResult struct {
	Probability float64
	Level       domain.RiskLevel
}

// mlRisks runs the model for the given students in the current semester, features cut at the present moment.
func (s *Performance) mlRisks(ctx context.Context, sn *Snapshots, ids []string) (map[string]mlResult, error) {
	art, err := RiskModel()
	if err != nil {
		return nil, fmt.Errorf("risk model: %w", err)
	}
	inputs, err := s.MLInputs(ctx, sn, ids, *sn.Current)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	out := make(map[string]mlResult, len(inputs))
	for id, in := range inputs {
		p := art.Model.Predict(ml.Extract(in.Snapshot, now, art.Data.Cohort.PointsCap))
		out[id] = mlResult{Probability: p, Level: mlLevel(p, sn.Cfg.RiskML.Medium, sn.Cfg.RiskML.High)}
	}
	return out, nil
}

// applyML replaces the level of every snapshot by the model's. The factual rule codes in Reasons and the
// rules' Score stay as they were.
func (s *Performance) applyML(ctx context.Context, sn *Snapshots, ids []string) error {
	res, err := s.mlRisks(ctx, sn, ids)
	if err != nil {
		return err
	}
	for id, r := range res {
		p := r.Probability
		st := sn.ByStudent[id]
		st.Probability, st.Method = &p, RiskMethodML
		st.Risk.Level = r.Level
	}
	return nil
}
