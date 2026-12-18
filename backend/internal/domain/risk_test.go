package domain

import (
	"reflect"
	"testing"
)

var riskParams = RiskParams{GPALow: 2.0, AttLow: 70, AttWarn: 80, DebtBelow: 50}

func fp(v float64) *float64 { return &v }

func TestAssessRiskGolden(t *testing.T) {
	gpa := 40.15 / 15
	att := 30.0 / 38.0 * 100
	r := AssessRisk(&gpa, &att, []string{"Discrete Mathematics"}, riskParams)
	if r.Level != RiskMedium || r.Score != 3 {
		t.Fatalf("got %s %d, want MEDIUM 3", r.Level, r.Score)
	}
	want := []string{"ATTENDANCE_WARNING", "DEBT:Discrete Mathematics"}
	if !reflect.DeepEqual(r.Reasons, want) {
		t.Fatalf("reasons %v, want %v", r.Reasons, want)
	}
}

func TestAssessRiskEachRuleAlone(t *testing.T) {
	cases := []struct {
		name    string
		gpa     *float64
		att     *float64
		debts   []string
		score   int
		level   RiskLevel
		reasons []string
	}{
		{"nothing wrong", fp(3.5), fp(95), nil, 0, RiskLow, []string{}},
		{"low GPA", fp(1.5), fp(95), nil, 2, RiskMedium, []string{ReasonLowGPA}},
		{"low attendance", fp(3.5), fp(60), nil, 2, RiskMedium, []string{ReasonLowAttendance}},
		{"attendance warning", fp(3.5), fp(75), nil, 1, RiskLow, []string{ReasonAttendanceWarning}},
		{"one debt", fp(3.5), fp(95), []string{"Math"}, 2, RiskMedium, []string{"DEBT:Math"}},
	}
	for _, c := range cases {
		r := AssessRisk(c.gpa, c.att, c.debts, riskParams)
		if r.Score != c.score || r.Level != c.level || !reflect.DeepEqual(r.Reasons, c.reasons) {
			t.Errorf("%s: got %+v, want score %d level %s reasons %v", c.name, r, c.score, c.level, c.reasons)
		}
	}
}

func TestAssessRiskBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		gpa   float64
		att   float64
		score int
	}{
		{"gpa exactly 2.0: no penalty", 2.0, 100, 0},
		{"gpa just below 2.0", 1.99, 100, 2},
		{"attendance exactly 70: warning tier", 3, 70, 1},
		{"attendance just below 70: low", 3, 69.99, 2},
		{"attendance exactly 80: no penalty", 3, 80, 0},
		{"attendance just below 80: warning", 3, 79.99, 1},
	}
	for _, c := range cases {
		gpa, att := c.gpa, c.att
		if got := AssessRisk(&gpa, &att, nil, riskParams).Score; got != c.score {
			t.Errorf("%s: score %d, want %d", c.name, got, c.score)
		}
	}
}

func TestAssessRiskLevelsAndCombinations(t *testing.T) {
	// two debts alone: 4 -> HIGH
	if r := AssessRisk(fp(3), fp(95), []string{"A", "B"}, riskParams); r.Level != RiskHigh || r.Score != 4 {
		t.Errorf("two debts: %+v", r)
	}
	// everything at once: 2 + 2 + 2 = 6
	r := AssessRisk(fp(1), fp(50), []string{"A"}, riskParams)
	if r.Level != RiskHigh || r.Score != 6 || !reflect.DeepEqual(r.Reasons, []string{"LOW_GPA", "LOW_ATTENDANCE", "DEBT:A"}) {
		t.Errorf("all rules: %+v", r)
	}
	// score 3 stays MEDIUM, 1 stays LOW (level boundaries)
	if r := AssessRisk(fp(3), fp(75), []string{"A"}, riskParams); r.Level != RiskMedium || r.Score != 3 {
		t.Errorf("score 3: %+v", r)
	}
	if r := AssessRisk(fp(3), fp(75), nil, riskParams); r.Level != RiskLow || r.Score != 1 {
		t.Errorf("score 1: %+v", r)
	}
}

func TestAssessRiskSkipsMissingInputs(t *testing.T) {
	r := AssessRisk(nil, nil, nil, riskParams)
	if r.Level != RiskLow || r.Score != 0 || r.Reasons == nil || len(r.Reasons) != 0 {
		t.Errorf("all inputs missing: %+v", r)
	}
	if r := AssessRisk(nil, fp(60), nil, riskParams); r.Score != 2 {
		t.Errorf("GPA skipped, attendance counted: %+v", r)
	}
	if r := AssessRisk(fp(1), nil, nil, riskParams); r.Score != 2 {
		t.Errorf("attendance skipped, GPA counted: %+v", r)
	}
}

func TestAssessRiskUsesParams(t *testing.T) {
	strict := RiskParams{GPALow: 3.0, AttLow: 90, AttWarn: 95, DebtBelow: 60}
	if r := AssessRisk(fp(2.5), fp(92), nil, strict); r.Score != 3 { // 2 (gpa) + 1 (warning)
		t.Errorf("custom thresholds: %+v", r)
	}
}
