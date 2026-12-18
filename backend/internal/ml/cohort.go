package ml

import (
	"math"
	"math/rand"
	"time"
)

// CohortParams describes the synthetic cohort. The numbers are plausible, documented choices, not values
// fitted to the rules baseline: the generator knows nothing about the risk rules, only about students
// (a latent ability and a latent engagement that drive marks, attendance and debts, plus semester shocks).
type CohortParams struct {
	Students    int     // number of student-semesters
	Seed        int64   // own random seed
	Correlation float64 // correlation between ability and engagement (default 0.4)
	Courses     int     // offerings per semester (default 4)
	Sessions    int     // sessions per semester (default 32)
	CutoffWeek  int     // the mid-semester cut, in weeks of a 16-week semester (default 8)
	DebtBelow   float64 // a final total below this is a debt (default 50)
	GPALow      float64 // label: a semester GPA below this counts as failing (default 2.0)
	PointsCap   int     // cap of the points feature (default 100)
}

// DefaultCohort returns the documented parameters.
func DefaultCohort(students int, seed int64) CohortParams {
	return CohortParams{
		Students: students, Seed: seed, Correlation: 0.4, Courses: 4, Sessions: 32,
		CutoffWeek: 8, DebtBelow: 50, GPALow: 2.0, PointsCap: 100,
	}
}

// Sample is one labelled student-semester.
type Sample struct {
	Snapshot StudentSnapshot
	Cutoff   time.Time
	// Label is 1 when the student ends the semester with at least one new debt or a semester GPA below GPALow.
	Label int
}

// Features returns the feature vector of the sample at its cutoff.
func (s Sample) Features(pointsCap int) []float64 { return Extract(s.Snapshot, s.Cutoff, pointsCap) }

// semesterStart is an arbitrary fixed date: the generator only needs relative days.
var semesterStart = time.Date(2000, 9, 4, 0, 0, 0, 0, time.UTC)

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// courseBase is the latent level of a course total: ability and engagement drive it, the shock is the
// semester's luck shared by all its courses.
func courseBase(ability, engagement, shock float64) float64 {
	return 74 + 9*ability + 4*engagement + shock
}

// gpaOfTotals is a simple monotone map used only to label synthetic data (the real scale lives in the
// database and is never used here): a total of 40 gives 0 and 100 gives 4.
func gpaOfTotals(totals []float64) float64 {
	var s float64
	for _, t := range totals {
		s += clamp((t-40)/15, 0, 4)
	}
	return s / float64(len(totals))
}

// GenerateCohort draws a deterministic synthetic cohort. Marks and attendance of the semester are generated
// in full, including the sessions after the cutoff, so the extractor's cutoff is exercised.
func GenerateCohort(p CohortParams) []Sample {
	rng := rand.New(rand.NewSource(p.Seed))
	out := make([]Sample, 0, p.Students)
	cutoff := semesterStart.AddDate(0, 0, 7*p.CutoffWeek)
	for i := 0; i < p.Students; i++ {
		ability := rng.NormFloat64()
		engagement := p.Correlation*ability + math.Sqrt(1-p.Correlation*p.Correlation)*rng.NormFloat64()
		snap := StudentSnapshot{}

		// Earlier semesters (0..3), each with its own shock.
		prior := rng.Intn(4)
		var gpaSum float64
		for k := 0; k < prior; k++ {
			shock := 5 * rng.NormFloat64()
			totals := make([]float64, p.Courses)
			for c := range totals {
				totals[c] = clamp(courseBase(ability, engagement, shock)+8*rng.NormFloat64(), 0, 100)
				if totals[c] < p.DebtBelow {
					snap.PriorDebts++
				}
			}
			g := gpaOfTotals(totals)
			snap.PriorGPAs = append(snap.PriorGPAs, g)
			gpaSum += g
		}
		if prior > 0 {
			cum := gpaSum / float64(prior)
			snap.CumGPA = &cum
		}

		// The semester: a mid-term mark (sometimes missing) and a final total per course.
		shock := 5 * rng.NormFloat64()
		totals := make([]float64, p.Courses)
		for c := range totals {
			base := courseBase(ability, engagement, shock)
			totals[c] = clamp(base+8*rng.NormFloat64(), 0, 100)
			missingP := 0.05
			if engagement < -1 {
				missingP = 0.2
			}
			if rng.Float64() < missingP {
				snap.RK1 = append(snap.RK1, nil)
				continue
			}
			m := clamp(base+9*rng.NormFloat64(), 0, 100)
			snap.RK1 = append(snap.RK1, &m)
		}

		// Attendance: engagement and ability move the chance of showing up.
		pPresent := clamp(0.84+0.06*engagement+0.02*ability+0.03*shock/5, 0.2, 0.99)
		for s := 0; s < p.Sessions; s++ {
			day := semesterStart.AddDate(0, 0, s*(7*16)/p.Sessions)
			status := StatusPresent
			switch r := rng.Float64(); {
			case r < 0.04:
				status = StatusExcused
			case r > pPresent:
				status = StatusAbsent
			case rng.Float64() < 0.08:
				status = StatusLate
			}
			snap.Attendance = append(snap.Attendance, AttendanceRecord{Date: day, Status: status})
		}

		// Achievement points: more likely for engaged students; 5, 10, 20 or 30 per confirmed item.
		for _, level := range []int{5, 10, 20, 30} {
			if rng.Float64() < clamp(0.10+0.08*engagement, 0, 0.5)/float64(level/5+1) {
				snap.Points += level
			}
		}

		label := 0
		for _, t := range totals {
			if t < p.DebtBelow {
				label = 1
			}
		}
		if gpaOfTotals(totals) < p.GPALow {
			label = 1
		}
		out = append(out, Sample{Snapshot: snap, Cutoff: cutoff, Label: label})
	}
	return out
}

// Matrix returns the feature matrix and the labels of a cohort.
func Matrix(samples []Sample, pointsCap int) ([][]float64, []int) {
	x := make([][]float64, len(samples))
	y := make([]int, len(samples))
	for i, s := range samples {
		x[i], y[i] = s.Features(pointsCap), s.Label
	}
	return x, y
}
