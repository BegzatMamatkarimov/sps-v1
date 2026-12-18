package service

import (
	"context"
	"fmt"
	"time"

	"sps/internal/domain"
)

// PerfConfig is everything the formulas take from the database: settings and the grade scale.
type PerfConfig struct {
	Weights domain.Weights
	Scale   domain.Scale
	Risk    domain.RiskParams
	Rating  domain.RatingParams
	// RiskMethod is "RULES" or "ML"; under ML the level comes from RiskML cut-offs on the model's probability.
	RiskMethod string
	RiskML     struct{ Medium, High float64 }
}

// Semester is a row of the semesters table.
type Semester struct {
	ID        string
	Name      string
	StartDate time.Time
	EndDate   time.Time
	IsCurrent bool
}

// LoadConfig reads settings (score_weights, risk, rating) and grade_scale.
func (s *Performance) LoadConfig(ctx context.Context) (PerfConfig, error) {
	var cfg PerfConfig
	settings, err := s.q.ListSettings(ctx)
	if err != nil {
		return cfg, fmt.Errorf("load settings: %w", err)
	}
	raw := make(map[string][]byte, len(settings))
	for _, r := range settings {
		raw[r.Key] = r.Value
	}

	w, err := readSetting(raw, "score_weights")
	if err != nil {
		return cfg, err
	}
	cfg.Weights = domain.Weights{RK1: w["rk1"], RK2: w["rk2"], Exam: w["exam"]}

	risk, err := readSetting(raw, "risk")
	if err != nil {
		return cfg, err
	}
	cfg.Risk = domain.RiskParams{GPALow: risk["gpa_low"], AttLow: risk["att_low"], AttWarn: risk["att_warn"], DebtBelow: int(risk["debt_below"])}

	rating, err := readSetting(raw, "rating")
	if err != nil {
		return cfg, err
	}
	cfg.Rating = domain.RatingParams{BonusMax: rating["bonus_max"], PointsCap: int(rating["points_cap"])}

	if cfg.RiskMethod, err = readStringSetting(raw, "risk_method"); err != nil {
		return cfg, err
	}
	riskML, err := readSetting(raw, "risk_ml")
	if err != nil {
		return cfg, err
	}
	cfg.RiskML.Medium, cfg.RiskML.High = riskML["medium"], riskML["high"]

	rows, err := s.q.ListGradeScale(ctx)
	if err != nil {
		return cfg, fmt.Errorf("load grade scale: %w", err)
	}
	scale := make([]domain.ScaleRow, len(rows))
	for i, r := range rows {
		scale[i] = domain.ScaleRow{Min: int(r.MinScore), Max: int(r.MaxScore), Letter: r.Letter, Points: r.Points}
	}
	if cfg.Scale, err = domain.NewScale(scale); err != nil {
		return cfg, fmt.Errorf("grade scale: %w", err)
	}
	return cfg, nil
}

// LoadSemesters returns all semesters, newest first.
func (s *Performance) LoadSemesters(ctx context.Context) ([]Semester, error) {
	rows, err := s.q.ListSemesters(ctx)
	if err != nil {
		return nil, fmt.Errorf("load semesters: %w", err)
	}
	out := make([]Semester, len(rows))
	for i, r := range rows {
		out[i] = Semester{ID: r.ID, Name: r.Name, StartDate: r.StartDate.Time, EndDate: r.EndDate.Time, IsCurrent: r.IsCurrent}
	}
	return out, nil
}
