package ml

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func f(v float64) *float64 { return &v }

func TestExtractFeatures(t *testing.T) {
	d := func(day int) time.Time { return semesterStart.AddDate(0, 0, day) }
	s := StudentSnapshot{
		PriorGPAs:  []float64{2.0, 3.0},
		CumGPA:     f(2.5),
		PriorDebts: 1,
		RK1:        []*float64{f(80), nil, f(60), nil},
		Attendance: []AttendanceRecord{
			{d(1), StatusPresent}, {d(2), StatusLate}, {d(3), StatusAbsent}, {d(4), StatusExcused},
			{d(5), StatusAbsent},                           // before the cutoff
			{d(70), StatusPresent}, {d(71), StatusPresent}, // after the cutoff: ignored
		},
		Points: 250,
	}
	got := Extract(s, d(10), 100)
	want := []float64{2.5, 1.0, 50, 1, 70, 0.5, 100}
	if len(got) != len(FeatureNames) || !reflect.DeepEqual(got, want) {
		t.Errorf("features %v, want %v", got, want)
	}
}

func TestExtractNeutralValuesForMissingInput(t *testing.T) {
	got := Extract(StudentSnapshot{}, semesterStart, 100)
	want := []float64{neutralGPA, 0, neutralAttendance, 0, neutralRK1, 0, 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("features %v, want %v", got, want)
	}
}

func TestRecordsAfterTheCutoffAreIgnored(t *testing.T) {
	cohort := GenerateCohort(DefaultCohort(50, 3))
	for _, s := range cohort {
		before := s.Features(100)
		// Rewriting every session after the cutoff must not change the features.
		altered := s
		altered.Snapshot.Attendance = append([]AttendanceRecord(nil), s.Snapshot.Attendance...)
		for i, a := range altered.Snapshot.Attendance {
			if a.Date.After(s.Cutoff) {
				altered.Snapshot.Attendance[i].Status = StatusAbsent
			}
		}
		if !reflect.DeepEqual(before, altered.Features(100)) {
			t.Fatal("a record after the cutoff changed the features")
		}
	}
}

func TestCohortIsDeterministicAndPlausible(t *testing.T) {
	a := GenerateCohort(DefaultCohort(2000, 11))
	b := GenerateCohort(DefaultCohort(2000, 11))
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed must give the same cohort")
	}
	if reflect.DeepEqual(a[0], GenerateCohort(DefaultCohort(1, 12))[0]) {
		t.Error("a different seed must give a different cohort")
	}
	var pos int
	var firstSemester int
	for _, s := range a {
		pos += s.Label
		if s.Snapshot.CumGPA == nil {
			firstSemester++
		}
		if len(s.Snapshot.RK1) != 4 || len(s.Snapshot.Attendance) != 32 {
			t.Fatalf("shape: %d marks, %d sessions", len(s.Snapshot.RK1), len(s.Snapshot.Attendance))
		}
	}
	rate := float64(pos) / float64(len(a))
	if rate < 0.15 || rate > 0.5 {
		t.Errorf("positive rate %.2f is implausible", rate)
	}
	if firstSemester == 0 || firstSemester == len(a) {
		t.Errorf("first-semester students: %d of %d", firstSemester, len(a))
	}
}

func TestMatrixAndSignal(t *testing.T) {
	x, y := Matrix(GenerateCohort(DefaultCohort(3000, 5)), 100)
	if len(x) != 3000 || len(x[0]) != len(FeatureNames) || len(y) != 3000 {
		t.Fatalf("shape %d x %d, %d labels", len(x), len(x[0]), len(y))
	}
	// The features carry signal about the label: a model beats chance clearly on held-out rows.
	m, err := Train(x[:2000], y[:2000], Options{LearningRate: 0.3, Epochs: 300, L2: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	auc, _ := AUC(m.PredictAll(x[2000:]), y[2000:])
	if auc < 0.75 || auc > 0.995 {
		t.Errorf("held-out AUC %.3f: the synthetic task must be learnable but not trivial", auc)
	}
	if math.IsNaN(m.Bias) {
		t.Error("bias is NaN")
	}
}
