package domain

import (
	"math"
	"testing"
)

// golden returns the completed offerings of the golden student (docs/testing.md#golden).
func golden() []Completed {
	return []Completed{
		{Subject: "Algorithms and Data Structures", Semester: "prev", Credits: 5, Total: 85, Points: 3.33},
		{Subject: "Databases", Semester: "prev", Credits: 3, Total: 68, Points: 2.00},
		{Subject: "Web Development", Semester: "prev", Credits: 4, Total: 97, Points: 4.00},
		{Subject: "Discrete Mathematics", Semester: "prev", Credits: 3, Total: 48, Points: 0.50},
	}
}

func TestGPAGolden(t *testing.T) {
	g := GPA(golden())
	if g == nil {
		t.Fatal("GPA is nil")
	}
	if math.Abs(*g-40.15/15) > 1e-9 {
		t.Fatalf("GPA %v, want 40.15/15 = %v", *g, 40.15/15)
	}
	if got := math.Round(*g*100) / 100; got != 2.68 {
		t.Fatalf("rounded GPA %v, want 2.68", got)
	}
	if got := CreditsEarned(golden(), 50); got != 12 {
		t.Fatalf("credits earned %d, want 12", got)
	}
}

func TestGPAEdgeCases(t *testing.T) {
	if GPA(nil) != nil || GPA([]Completed{}) != nil {
		t.Error("no completed offerings: GPA must be nil")
	}
	if GPA([]Completed{{Credits: 0, Points: 4}}) != nil {
		t.Error("zero credits: GPA must be nil")
	}
	// different credits weigh differently: (4*1 + 2*3) / 4 = 2.5
	if g := GPA([]Completed{{Credits: 1, Points: 4}, {Credits: 3, Points: 2}}); g == nil || *g != 2.5 {
		t.Errorf("weighted GPA: %v", g)
	}
	// FX counts with 0.5, it is not skipped
	if g := GPA([]Completed{{Credits: 2, Points: 0.5}}); g == nil || *g != 0.5 {
		t.Errorf("FX: %v", g)
	}
	if got := CreditsEarned(nil, 50); got != 0 {
		t.Errorf("credits of nothing: %d", got)
	}
	// boundary: total exactly at debtBelow earns credits, one below does not
	items := []Completed{{Credits: 3, Total: 50}, {Credits: 2, Total: 49}}
	if got := CreditsEarned(items, 50); got != 3 {
		t.Errorf("boundary credits: %d", got)
	}
}

func TestDebts(t *testing.T) {
	if got := Debts(golden(), 50); len(got) != 1 || got[0] != "Discrete Mathematics" {
		t.Errorf("golden debts: %v", got)
	}
	if got := Debts(nil, 50); len(got) != 0 {
		t.Errorf("no items: %v", got)
	}
	items := []Completed{{Subject: "A", Total: 49}, {Subject: "B", Total: 50}, {Subject: "C", Total: 10}}
	if got := Debts(items, 50); len(got) != 2 || got[0] != "A" || got[1] != "C" {
		t.Errorf("two debts, input order: %v", got)
	}
}

func TestGPAByTrend(t *testing.T) {
	items := []Completed{
		{Semester: "s1", Credits: 4, Points: 4}, {Semester: "s1", Credits: 4, Points: 2},
		{Semester: "s2", Credits: 3, Points: 3},
		{Semester: "empty", Credits: 0, Points: 4},
	}
	got := GPAByTrend(items)
	if len(got) != 2 || got[0].Semester != "s1" || got[0].GPA != 3 || got[1].Semester != "s2" || got[1].GPA != 3 {
		t.Fatalf("trend: %+v", got)
	}
	if len(GPAByTrend(nil)) != 0 {
		t.Error("empty input gives an empty trend")
	}
	g := GPAByTrend(golden())
	if len(g) != 1 || math.Abs(g[0].GPA-40.15/15) > 1e-9 {
		t.Errorf("golden trend: %+v", g)
	}
}
