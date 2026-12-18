package ml

import (
	"math"
	"time"
)

// Attendance statuses as stored in the database.
const (
	StatusPresent = "PRESENT"
	StatusLate    = "LATE"
	StatusAbsent  = "ABSENT"
	StatusExcused = "EXCUSED"
)

// AttendanceRecord is one class session of one student.
type AttendanceRecord struct {
	Date   time.Time
	Status string
}

// StudentSnapshot is everything the model may know about one student in one semester. It is a plain value,
// independent of the database, so the same extractor serves training and live inference.
type StudentSnapshot struct {
	PriorGPAs  []float64          // GPA of every earlier completed semester, oldest first
	CumGPA     *float64           // cumulative GPA of the earlier semesters; nil for a first-semester student
	PriorDebts int                // earlier subjects finished below the debt threshold
	RK1        []*float64         // first midterm of every offering of the semester (0..100); nil = no mark
	Attendance []AttendanceRecord // sessions of the semester; the extractor ignores those after the cutoff
	Points     int                // confirmed achievement points
}

// FeatureNames lists the features in the order of Extract. The order is part of the model artifact.
var FeatureNames = []string{
	"cum_gpa",
	"gpa_change",
	"attendance",
	"prior_debts",
	"rk1_mean",
	"rk1_missing",
	"points",
}

// Neutral values for missing inputs. They are fixed constants of the feature definition, not tunable
// thresholds: a student without history looks "average", and the missing-mark share carries the rest.
const (
	neutralGPA        = 2.5
	neutralAttendance = 80.0
	neutralRK1        = 60.0
)

// Extract builds the feature vector as of the cutoff. Attendance after the cutoff is ignored, excused
// sessions do not count. Points are capped at pointsCap so one outlier cannot dominate.
func Extract(s StudentSnapshot, cutoff time.Time, pointsCap int) []float64 {
	cum := neutralGPA
	if s.CumGPA != nil {
		cum = *s.CumGPA
	}
	change := 0.0
	if n := len(s.PriorGPAs); n >= 2 {
		change = s.PriorGPAs[n-1] - s.PriorGPAs[n-2]
	}
	var attended, counted int
	for _, a := range s.Attendance {
		if a.Date.After(cutoff) || a.Status == StatusExcused {
			continue
		}
		counted++
		if a.Status == StatusPresent || a.Status == StatusLate {
			attended++
		}
	}
	att := neutralAttendance
	if counted > 0 {
		att = 100 * float64(attended) / float64(counted)
	}
	var sum float64
	var have int
	for _, m := range s.RK1 {
		if m != nil {
			sum += *m
			have++
		}
	}
	rk1, missing := neutralRK1, 0.0
	if have > 0 {
		rk1 = sum / float64(have)
	}
	if len(s.RK1) > 0 {
		missing = float64(len(s.RK1)-have) / float64(len(s.RK1))
	}
	pts := math.Min(float64(s.Points), float64(pointsCap))
	return []float64{cum, change, att, float64(s.PriorDebts), rk1, missing, pts}
}
