package domain

import (
	"math"
	"testing"
)

func TestAttendanceRateGolden(t *testing.T) {
	c := AttendanceCounts{Present: 28, Late: 2, Absent: 8, Excused: 2}
	r := AttendanceRate(c)
	if r == nil || math.Abs(*r-30.0/38.0*100) > 1e-9 {
		t.Fatalf("rate %v, want 30/38", r)
	}
	if got := math.Round(*r); got != 79 {
		t.Fatalf("rounded %v, want 79", got)
	}
	if c.Sum() != 40 {
		t.Fatalf("sum %d", c.Sum())
	}
}

func TestAttendanceRateEdgeCases(t *testing.T) {
	if AttendanceRate(AttendanceCounts{}) != nil {
		t.Error("no sessions: nil")
	}
	if AttendanceRate(AttendanceCounts{Excused: 5}) != nil {
		t.Error("all excused: nil")
	}
	if r := AttendanceRate(AttendanceCounts{Late: 4}); r == nil || *r != 100 {
		t.Errorf("late counts as attended: %v", r)
	}
	if r := AttendanceRate(AttendanceCounts{Absent: 3}); r == nil || *r != 0 {
		t.Errorf("only absences: %v", r)
	}
	// excused sessions are removed from the denominator, not counted as attended
	if r := AttendanceRate(AttendanceCounts{Present: 1, Absent: 1, Excused: 10}); r == nil || *r != 50 {
		t.Errorf("excused ignored: %v", r)
	}
}

func TestAttendanceCountsAdd(t *testing.T) {
	a := AttendanceCounts{1, 2, 3, 4}
	b := AttendanceCounts{10, 20, 30, 40}
	if got := a.Add(b); got != (AttendanceCounts{11, 22, 33, 44}) {
		t.Fatalf("%+v", got)
	}
}
