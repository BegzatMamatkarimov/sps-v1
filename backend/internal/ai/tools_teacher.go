package ai

import (
	"context"
	"encoding/json"

	"sps/internal/auth"
	"sps/internal/domain"
)

var teacher = []auth.Role{auth.RoleTeacher}

// teacherTools are the TEACHER tools of docs/ai-assistant.md#tools (list_events is shared, see studentTools).
func teacherTools(s Services) []Tool {
	return []Tool{
		{
			Name:        "get_students_at_risk",
			Description: "Students of the teacher's own offerings (current semester) with MEDIUM or HIGH academic risk, with risk level and reason codes.",
			Schema:      json.RawMessage(noArgs),
			Roles:       teacher,
			Run: func(ctx context.Context, a auth.Actor, _ json.RawMessage) (any, error) {
				return studentsAtRisk(ctx, s, a)
			},
		},
		{
			Name:        "get_offering_stats",
			Description: "Statistics of the teacher's own offerings (current semester): average total, grade distribution by letter, attendance rate, number of students at risk. Optionally filtered by subject name.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"subject":{"type":"string","description":"part of the subject name or code"}}}`),
			Roles:       teacher,
			Run: func(ctx context.Context, a auth.Actor, args json.RawMessage) (any, error) {
				return offeringStats(ctx, s, a, args)
			},
		},
	}
}

type atRiskStudent struct {
	Name    string           `json:"name"`
	Group   string           `json:"group"`
	Level   domain.RiskLevel `json:"level"`
	Reasons []string         `json:"reasons"`
}

type atRiskResult struct {
	Count int             `json:"count"`
	Items []atRiskStudent `json:"items"`
}

func studentsAtRisk(ctx context.Context, s Services, a auth.Actor) (any, error) {
	list, err := s.Teacher.AtRisk(ctx, a)
	if err != nil {
		return nil, err
	}
	shown, total := capList(list)
	out := atRiskResult{Count: total, Items: []atRiskStudent{}}
	for _, x := range shown {
		reasons := x.Risk.Reasons
		if reasons == nil {
			reasons = []string{}
		}
		out.Items = append(out.Items, atRiskStudent{Name: x.FullName, Group: x.GroupName, Level: x.Risk.Level, Reasons: reasons})
	}
	return out, nil
}

type offeringsResult struct {
	Count int `json:"count"`
	Items any `json:"items"`
}

func offeringStats(ctx context.Context, s Services, a auth.Actor, args json.RawMessage) (any, error) {
	var in struct {
		Subject string `json:"subject"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	list, err := s.Teacher.OfferingStats(ctx, a, in.Subject)
	if err != nil {
		return nil, err
	}
	shown, total := capList(list)
	return offeringsResult{Count: total, Items: shown}, nil
}
