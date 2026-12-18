package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"sps/internal/domain"
)

// Defaults from docs/data-model.md#defaults. Thresholds, weights and scales live in the database,
// never in code; this is the only place that writes them.

type scaleRow struct {
	min, max int
	letter   string
	points   float64
}

var gradeScale = []scaleRow{
	{95, 100, "A", 4.00}, {90, 94, "A-", 3.67}, {85, 89, "B+", 3.33}, {80, 84, "B", 3.00},
	{75, 79, "B-", 2.67}, {70, 74, "C+", 2.33}, {65, 69, "C", 2.00}, {60, 64, "C-", 1.67},
	{55, 59, "D+", 1.33}, {50, 54, "D", 1.00}, {25, 49, "FX", 0.50}, {0, 24, "F", 0.00},
}

var achievementTypes = []string{"HACKATHON", "OLYMPIAD", "CERTIFICATE", "PUBLICATION", "SPORT"}

var achievementLevelPoints = []struct {
	level  string
	points int
}{{"PARTICIPANT", 5}, {"FINALIST", 10}, {"PRIZE", 20}, {"WINNER", 30}}

var settingsRows = []struct{ key, json string }{
	{"score_weights", `{"rk1":0.3,"rk2":0.3,"exam":0.4}`},
	{"risk", `{"gpa_low":2.0,"att_low":70,"att_warn":80,"debt_below":50}`},
	{"rating", `{"bonus_max":1.0,"points_cap":100}`},
	{"risk_method", `"RULES"`},
	{"risk_ml", `{"medium":0.35,"high":0.65}`},
	{"recommend", `{"strong_min":80,"limit":5}`},
}

// Execer is what InsertReference needs: a transaction or a pool.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// InsertReference inserts grade_scale, achievement_points and settings (the defaults of data-model.md).
// It is idempotent and never overwrites the dean's edits: the scale and the points table are filled only while
// they are empty (a per-key "do nothing" would bring back a boundary row the dean has moved or removed), and a
// setting is inserted only when its key is missing.
func InsertReference(ctx context.Context, ex Execer) error {
	// One statement per table: "not exists" is decided once for the whole table, not per row. The values are
	// constants of this file, never user input.
	var scale []string
	for _, r := range gradeScale {
		scale = append(scale, fmt.Sprintf("(%d, %d, '%s', %.2f)", r.min, r.max, r.letter, r.points))
	}
	if _, err := ex.Exec(ctx, `insert into grade_scale (min_score, max_score, letter, points)
		select * from (values `+strings.Join(scale, ", ")+`) as v
		where not exists (select 1 from grade_scale)`); err != nil {
		return err
	}
	var points []string
	for _, t := range achievementTypes {
		for _, l := range achievementLevelPoints {
			points = append(points, fmt.Sprintf("('%s'::achievement_type, '%s'::achievement_level, %d)", t, l.level, l.points))
		}
	}
	if _, err := ex.Exec(ctx, `insert into achievement_points (type, level, points)
		select * from (values `+strings.Join(points, ", ")+`) as v
		where not exists (select 1 from achievement_points)`); err != nil {
		return err
	}
	for _, r := range settingsRows {
		if _, err := ex.Exec(ctx, "insert into settings (key, value) values ($1, $2::jsonb) on conflict do nothing", r.key, r.json); err != nil {
			return err
		}
	}
	return nil
}

func (s *state) reference() error { return InsertReference(s.ctx, s.tx) }

// DefaultRiskParams returns the default `risk` setting as thresholds. The risk model's rules baseline uses it,
// so the number lives in one place only (settingsRows above).
func DefaultRiskParams() (domain.RiskParams, error) {
	for _, r := range settingsRows {
		if r.key != "risk" {
			continue
		}
		var v struct {
			GPALow    float64 `json:"gpa_low"`
			AttLow    float64 `json:"att_low"`
			AttWarn   float64 `json:"att_warn"`
			DebtBelow int     `json:"debt_below"`
		}
		if err := json.Unmarshal([]byte(r.json), &v); err != nil {
			return domain.RiskParams{}, err
		}
		return domain.RiskParams{GPALow: v.GPALow, AttLow: v.AttLow, AttWarn: v.AttWarn, DebtBelow: v.DebtBelow}, nil
	}
	return domain.RiskParams{}, errors.New("seed: default risk setting is missing")
}
