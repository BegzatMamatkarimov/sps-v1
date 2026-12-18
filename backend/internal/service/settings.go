package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Settings is the dean's editor of the configuration: settings, grade scale and achievement points.
// Everything is validated by the code that reads it (settings_spec.go, domain.NewScale).
type Settings struct {
	pool *pgxpool.Pool
	q    *store.Queries

	notify *Notifier
}

// SetNotifier turns on the risk-change notices after a settings change.
func (s *Settings) SetNotifier(n *Notifier) { s.notify = n }

func NewSettings(pool *pgxpool.Pool, q *store.Queries) *Settings {
	return &Settings{pool: pool, q: q}
}

// ScaleItem is a row of the grade scale.
type ScaleItem struct {
	Min    int     `json:"min" validate:"min=0,max=100"`
	Max    int     `json:"max" validate:"min=0,max=100"`
	Letter string  `json:"letter" validate:"required,max=4"`
	Points float64 `json:"points" validate:"min=0,max=4"`
}

// PointsItem is a cell of the achievement points table.
type PointsItem struct {
	Type   string `json:"type" validate:"required,oneof=HACKATHON OLYMPIAD CERTIFICATE PUBLICATION SPORT"`
	Level  string `json:"level" validate:"required,oneof=PARTICIPANT FINALIST PRIZE WINNER"`
	Points int    `json:"points" validate:"min=0,max=1000"`
}

// SettingValueInput is the body of PUT /dean/settings/{key}.
// The value is a flat object of numbers, or a string for the keys of stringSettings.
type SettingValueInput struct {
	Value json.RawMessage `json:"value" validate:"required"`
}

// ScaleInput is the body of PUT /dean/grade-scale.
type ScaleInput struct {
	Items []ScaleItem `json:"items" validate:"required,min=1,max=30,dive"`
}

// PointsInput is the body of PUT /dean/achievement-points: every cell (5 types × 4 levels) at once.
type PointsInput struct {
	Items []PointsItem `json:"items" validate:"required,min=1,max=20,dive"`
}

// SettingsDTO is the answer of GET /dean/settings.
type SettingsDTO struct {
	Settings          map[string]json.RawMessage `json:"settings"`
	GradeScale        []ScaleItem                `json:"gradeScale"`
	AchievementPoints []PointsItem               `json:"achievementPoints"`
}

var pointLevels = []string{"PARTICIPANT", "FINALIST", "PRIZE", "WINNER"}

func (s *Settings) scale(ctx context.Context, q *store.Queries) ([]ScaleItem, error) {
	rows, err := q.ListGradeScale(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ScaleItem, len(rows))
	for i, r := range rows {
		out[i] = ScaleItem{Min: int(r.MinScore), Max: int(r.MaxScore), Letter: r.Letter, Points: r.Points}
	}
	return out, nil
}

func (s *Settings) points(ctx context.Context, q *store.Queries) ([]PointsItem, error) {
	rows, err := q.ListAchievementPoints(ctx)
	if err != nil {
		return nil, err
	}
	byCell := map[string]int{}
	for _, r := range rows {
		byCell[r.Type+"/"+r.Level] = int(r.Points)
	}
	out := make([]PointsItem, 0, len(rows))
	for _, t := range achievementTypes {
		for _, l := range pointLevels {
			if p, ok := byCell[t+"/"+l]; ok {
				out = append(out, PointsItem{Type: t, Level: l, Points: p})
			}
		}
	}
	return out, nil
}

// Get returns every setting plus the grade scale and the points table.
func (s *Settings) Get(ctx context.Context, a auth.Actor) (SettingsDTO, error) {
	if err := requireDean(a); err != nil {
		return SettingsDTO{}, err
	}
	rows, err := s.q.ListSettings(ctx)
	if err != nil {
		return SettingsDTO{}, err
	}
	out := SettingsDTO{Settings: make(map[string]json.RawMessage, len(rows))}
	for _, r := range rows {
		out.Settings[r.Key] = r.Value
	}
	if out.GradeScale, err = s.scale(ctx, s.q); err != nil {
		return SettingsDTO{}, err
	}
	if out.AchievementPoints, err = s.points(ctx, s.q); err != nil {
		return SettingsDTO{}, err
	}
	return out, nil
}

// PutSetting validates and stores one setting. An unknown key is "not found".
func (s *Settings) PutSetting(ctx context.Context, a auth.Actor, key string, in SettingValueInput) (any, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	var value any
	if _, isString := stringSettings[key]; isString {
		var v string
		if err := json.Unmarshal(in.Value, &v); err != nil || !validString(key, v) {
			return nil, httpx.ErrValidation{Fields: map[string]string{"value": "invalid"}}
		}
		value = v
	} else {
		var v map[string]float64
		if err := json.Unmarshal(in.Value, &v); err != nil {
			if _, known := settingSpecs[key]; !known {
				return nil, httpx.ErrNotFound
			}
			return nil, httpx.ErrValidation{Fields: map[string]string{"value": "invalid"}}
		}
		if err := validateSetting(key, v); err != nil {
			return nil, err
		}
		value = v
	}
	b, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	moves := movesRisk(key)
	if moves {
		s.notify.RiskBaselineAll(ctx)
	}
	if err := s.q.UpsertSetting(ctx, store.UpsertSettingParams{Key: key, Column2: b}); err != nil {
		return nil, err
	}
	if moves {
		s.notify.RiskCheckAll(ctx)
	}
	return value, nil
}

// PutGradeScale replaces the whole scale. It must cover 0..100 without gaps or overlaps.
func (s *Settings) PutGradeScale(ctx context.Context, a auth.Actor, in ScaleInput) ([]ScaleItem, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	rows := make([]domain.ScaleRow, len(in.Items))
	for i, it := range in.Items {
		rows[i] = domain.ScaleRow{Min: it.Min, Max: it.Max, Letter: strings.TrimSpace(it.Letter), Points: it.Points}
		if rows[i].Letter == "" {
			return nil, httpx.ErrValidation{Fields: map[string]string{"items[" + strconv.Itoa(i) + "].letter": "required"}}
		}
	}
	if _, err := domain.NewScale(rows); err != nil {
		return nil, httpx.ErrValidation{Fields: map[string]string{"items": "invalid"}}
	}
	s.notify.RiskBaselineAll(ctx)
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.DeleteGradeScale(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			if err := q.InsertGradeScaleRow(ctx, store.InsertGradeScaleRowParams{MinScore: int32(r.Min), MaxScore: int32(r.Max), Letter: r.Letter, Points: r.Points}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.notify.RiskCheckAll(ctx)
	return s.scale(ctx, s.q)
}

// PutAchievementPoints stores all 20 cells. Points already granted to approved achievements stay as they are.
func (s *Settings) PutAchievementPoints(ctx context.Context, a auth.Actor, in PointsInput) ([]PointsItem, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for i, it := range in.Items {
		cell := it.Type + "/" + it.Level
		if seen[cell] {
			return nil, httpx.ErrValidation{Fields: map[string]string{fmt.Sprintf("items[%d]", i): "invalid"}}
		}
		seen[cell] = true
	}
	if len(seen) != len(achievementTypes)*len(pointLevels) {
		return nil, httpx.ErrValidation{Fields: map[string]string{"items": "invalid"}} // every cell must be sent
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, it := range in.Items {
			if err := q.UpsertAchievementPoints(ctx, store.UpsertAchievementPointsParams{Column1: store.AchievementType(it.Type), Column2: store.AchievementLevel(it.Level), Points: int32(it.Points)}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.points(ctx, s.q)
}

// movesRisk says whether a setting can change a student's risk level (the rating and the recommender cannot).
func movesRisk(key string) bool {
	switch key {
	case "score_weights", "risk", "risk_ml", "risk_method":
		return true
	}
	return false
}
