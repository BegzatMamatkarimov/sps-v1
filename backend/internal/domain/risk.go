package domain

import "fmt"

// RiskParams are the thresholds from settings.risk.
type RiskParams struct {
	GPALow    float64 // cumulative GPA below this is a risk (gpa_low)
	AttLow    float64 // attendance below this is a risk (att_low), percent
	AttWarn   float64 // attendance below this is a warning (att_warn), percent
	DebtBelow int     // a completed offering with a total below this is a debt (debt_below)
}

type RiskLevel string

const (
	RiskLow    RiskLevel = "LOW"
	RiskMedium RiskLevel = "MEDIUM"
	RiskHigh   RiskLevel = "HIGH"
)

// Reason codes of a risk assessment.
const (
	ReasonLowGPA            = "LOW_GPA"
	ReasonLowAttendance     = "LOW_ATTENDANCE"
	ReasonAttendanceWarning = "ATTENDANCE_WARNING"
	ReasonDebtPrefix        = "DEBT:"
)

// Risk is the result of the RULES method.
type Risk struct {
	Level   RiskLevel
	Score   int
	Reasons []string
}

// AssessRisk applies the rules: Score = [gpa < GPALow ? 2 : 0] + [att < AttLow ? 2 : att < AttWarn ? 1 : 0]
// + 2 × debts. A nil gpa or attendance is skipped. Level: 0–1 LOW, 2–3 MEDIUM, ≥ 4 HIGH.
// debts are the subject names of completed offerings below DebtBelow.
func AssessRisk(gpa *float64, attendance *float64, debts []string, p RiskParams) Risk {
	r := Risk{Level: RiskLow, Reasons: []string{}}
	if gpa != nil && *gpa < p.GPALow {
		r.Score += 2
		r.Reasons = append(r.Reasons, ReasonLowGPA)
	}
	if attendance != nil {
		switch {
		case *attendance < p.AttLow:
			r.Score += 2
			r.Reasons = append(r.Reasons, ReasonLowAttendance)
		case *attendance < p.AttWarn:
			r.Score++
			r.Reasons = append(r.Reasons, ReasonAttendanceWarning)
		}
	}
	for _, subject := range debts {
		r.Score += 2
		r.Reasons = append(r.Reasons, fmt.Sprintf("%s%s", ReasonDebtPrefix, subject))
	}
	switch {
	case r.Score >= 4:
		r.Level = RiskHigh
	case r.Score >= 2:
		r.Level = RiskMedium
	}
	return r
}
