package service

import (
	"context"
	"sort"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/ml"
	"sps/internal/store"
)

// RiskInsight serves the dean's risk model page: what the model is and how it differs from the rules.
type RiskInsight struct {
	q    *store.Queries
	perf *Performance
}

func NewRiskInsight(q *store.Queries, perf *Performance) *RiskInsight {
	return &RiskInsight{q: q, perf: perf}
}

// Coefficient is the weight of one feature (in standardised units: a larger weight moves the log-odds more).
type Coefficient struct {
	Feature string  `json:"feature"`
	Weight  float64 `json:"weight"`
}

// RiskModelDTO is GET /dean/risk-model. All metrics are from the synthetic test cohort (see data.source).
type RiskModelDTO struct {
	Method  string `json:"method"` // the setting risk_method in force now
	Cutoffs struct {
		Medium float64 `json:"medium"`
		High   float64 `json:"high"`
	} `json:"cutoffs"`
	Threshold    float64            `json:"threshold"` // probability threshold of the confusion matrix
	CVAUC        float64            `json:"cvAuc"`
	Bias         float64            `json:"bias"`
	Coefficients []Coefficient      `json:"coefficients"`
	Data         ml.DataDescription `json:"data"`
	Metrics      struct {
		ML    ml.Metrics `json:"ml"`
		Rules ml.Metrics `json:"rules"`
	} `json:"metrics"`
}

// Model returns the artifact's description plus the cut-offs in force.
func (s *RiskInsight) Model(ctx context.Context, a auth.Actor) (RiskModelDTO, error) {
	if err := requireDean(a); err != nil {
		return RiskModelDTO{}, err
	}
	art, err := RiskModel()
	if err != nil {
		return RiskModelDTO{}, err
	}
	cfg, err := s.perf.LoadConfig(ctx)
	if err != nil {
		return RiskModelDTO{}, err
	}
	out := RiskModelDTO{
		Method: cfg.RiskMethod, Threshold: art.Threshold, CVAUC: art.CVAUC, Bias: art.Model.Bias,
		Data: art.Data, Coefficients: make([]Coefficient, len(art.Features)),
	}
	out.Cutoffs.Medium, out.Cutoffs.High = cfg.RiskML.Medium, cfg.RiskML.High
	for i, f := range art.Features {
		out.Coefficients[i] = Coefficient{Feature: f, Weight: art.Model.Weights[i]}
	}
	out.Metrics.ML, out.Metrics.Rules = art.Test, art.Baseline
	return out, nil
}

// LevelAnswer is one method's answer for a student.
type LevelAnswer struct {
	Level       domain.RiskLevel `json:"level"`
	Score       *int             `json:"score,omitempty"` // the rules only; 0 is a real score
	Probability *float64         `json:"probability,omitempty"`
}

// DisagreementDTO is a student the two methods place differently.
type DisagreementDTO struct {
	StudentID string      `json:"studentId"`
	FullName  string      `json:"fullName"`
	GroupName string      `json:"groupName"`
	Rules     LevelAnswer `json:"rules"`
	ML        LevelAnswer `json:"ml"`
}

// RiskCompareDTO is GET /dean/risk-compare. The matrix is indexed [rules level][ML level] in the order of
// `levels`; the diagonal is agreement.
type RiskCompareDTO struct {
	Levels        []domain.RiskLevel `json:"levels"`
	Matrix        [3][3]int          `json:"matrix"`
	Total         int                `json:"total"`
	Agree         int                `json:"agree"`
	Disagreements []DisagreementDTO  `json:"disagreements"`
}

var compareLevels = []domain.RiskLevel{domain.RiskLow, domain.RiskMedium, domain.RiskHigh}

func levelIndex(l domain.RiskLevel) int {
	for i, v := range compareLevels {
		if v == l {
			return i
		}
	}
	return 0
}

const maxDisagreements = 50

// Compare runs both methods over every student now, whatever risk_method says. The list holds the biggest
// disagreements first (two levels apart before one), at most maxDisagreements rows.
func (s *RiskInsight) Compare(ctx context.Context, a auth.Actor) (RiskCompareDTO, error) {
	if err := requireDean(a); err != nil {
		return RiskCompareDTO{}, err
	}
	out := RiskCompareDTO{Levels: compareLevels, Disagreements: []DisagreementDTO{}}
	people, err := s.q.ListStudentsForDean(ctx, store.ListStudentsForDeanParams{})
	if err != nil {
		return out, err
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return out, err
	}
	if sn.Current == nil {
		return out, nil // no current semester: nothing to compare yet
	}
	res, err := s.perf.mlRisks(ctx, sn, ids)
	if err != nil {
		return out, err
	}
	type rank struct {
		d    DisagreementDTO
		gap  int
		prob float64
	}
	var diff []rank
	for _, p := range people {
		st, m := sn.ByStudent[p.StudentID], res[p.StudentID]
		rules := st.RulesRisk
		i, j := levelIndex(rules.Level), levelIndex(m.Level)
		out.Matrix[i][j]++
		out.Total++
		if i == j {
			out.Agree++
			continue
		}
		prob := m.Probability
		gap := i - j
		if gap < 0 {
			gap = -gap
		}
		diff = append(diff, rank{gap: gap, prob: prob, d: DisagreementDTO{
			StudentID: p.StudentID, FullName: p.FullName, GroupName: p.GroupName,
			Rules: LevelAnswer{Level: rules.Level, Score: &rules.Score},
			ML:    LevelAnswer{Level: m.Level, Probability: &prob},
		}})
	}
	sort.SliceStable(diff, func(i, j int) bool {
		if diff[i].gap != diff[j].gap {
			return diff[i].gap > diff[j].gap
		}
		if diff[i].prob != diff[j].prob {
			return diff[i].prob > diff[j].prob
		}
		return diff[i].d.FullName < diff[j].d.FullName
	})
	for i := 0; i < len(diff) && i < maxDisagreements; i++ {
		out.Disagreements = append(out.Disagreements, diff[i].d)
	}
	return out, nil
}
