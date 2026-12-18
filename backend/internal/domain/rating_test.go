package domain

import (
	"math"
	"reflect"
	"testing"
)

var ratingParams = RatingParams{BonusMax: 1.0, PointsCap: 100}

func ids(r []Ranked) []string {
	out := make([]string, len(r))
	for i, x := range r {
		out[i] = x.StudentID
	}
	return out
}

func ranks(r []Ranked) []int {
	out := make([]int, len(r))
	for i, x := range r {
		out[i] = x.Rank
	}
	return out
}

func TestScoreGolden(t *testing.T) {
	e := Entry{GPA: 40.15 / 15, Points: 30}
	s := Score(e, ModeGPAPlus, ratingParams)
	if math.Abs(s-(40.15/15+0.3)) > 1e-9 {
		t.Fatalf("score %v", s)
	}
	if got := math.Round(s*100) / 100; got != 2.98 {
		t.Fatalf("rounded score %v, want 2.98", got)
	}
	if Score(e, ModeGPA, ratingParams) != e.GPA {
		t.Fatal("mode gpa ignores points")
	}
}

func TestScoreCap(t *testing.T) {
	p := RatingParams{BonusMax: 1.0, PointsCap: 100}
	if got := Score(Entry{GPA: 3, Points: 100}, ModeGPAPlus, p); got != 4 {
		t.Errorf("at the cap: %v", got)
	}
	if got := Score(Entry{GPA: 3, Points: 500}, ModeGPAPlus, p); got != 4 {
		t.Errorf("above the cap is clamped: %v", got)
	}
	if got := Score(Entry{GPA: 3, Points: -5}, ModeGPAPlus, p); got != 3 {
		t.Errorf("negative points give no bonus: %v", got)
	}
	if got := Score(Entry{GPA: 3, Points: 50}, ModeGPAPlus, RatingParams{BonusMax: 1, PointsCap: 0}); got != 3 {
		t.Errorf("zero cap disables the bonus (no division by zero): %v", got)
	}
}

func TestRankOrderAndModeSwitch(t *testing.T) {
	entries := []Entry{
		{StudentID: "a", Name: "Anna", GPA: 3.5, Points: 0},
		{StudentID: "b", Name: "Boris", GPA: 3.2, Points: 100}, // 4.2 in gpa_plus
		{StudentID: "c", Name: "Clara", GPA: 3.0, Points: 50},  // 3.5 in gpa_plus
	}
	if got := ids(Rank(entries, ModeGPA, ratingParams)); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("mode gpa: %v", got)
	}
	r := Rank(entries, ModeGPAPlus, ratingParams)
	if got := ids(r); !reflect.DeepEqual(got, []string{"b", "a", "c"}) {
		t.Errorf("mode gpa_plus reorders: %v", got)
	}
	// Anna (3.5) and Clara (3.5) have the same score but different GPA: not a tie, higher GPA first
	if got := ranks(r); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("ranks: %v", got)
	}
}

func TestRankTies(t *testing.T) {
	entries := []Entry{
		{StudentID: "d", Name: "Dana", GPA: 3.0},
		{StudentID: "a", Name: "Anna", GPA: 3.8},
		{StudentID: "c", Name: "Clara", GPA: 3.0},
		{StudentID: "b", Name: "Boris", GPA: 3.0},
		{StudentID: "e", Name: "Egor", GPA: 2.0},
	}
	r := Rank(entries, ModeGPA, ratingParams)
	// competition ranking: 1, 2, 2, 2, 5; ties ordered by name
	if got := ranks(r); !reflect.DeepEqual(got, []int{1, 2, 2, 2, 5}) {
		t.Errorf("ranks: %v", got)
	}
	if got := ids(r); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("order: %v", got)
	}
}

func TestRankTieWithBonus(t *testing.T) {
	// the same score from different GPA and points is not a shared place: the higher GPA ranks first
	entries := []Entry{
		{StudentID: "x", Name: "X", GPA: 3.0, Points: 100}, // 4.0
		{StudentID: "y", Name: "Y", GPA: 4.0, Points: 0},   // 4.0
	}
	r := Rank(entries, ModeGPAPlus, ratingParams)
	if got := ids(r); !reflect.DeepEqual(got, []string{"y", "x"}) {
		t.Errorf("order: %v", got)
	}
	if got := ranks(r); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("ranks: %v", got)
	}
}

func TestRankIsStableAndDoesNotModifyInput(t *testing.T) {
	entries := []Entry{{StudentID: "2", Name: "Same", GPA: 3}, {StudentID: "1", Name: "Same", GPA: 3}}
	r := Rank(entries, ModeGPA, ratingParams)
	if entries[0].StudentID != "2" {
		t.Error("input was reordered")
	}
	if got := ids(r); !reflect.DeepEqual(got, []string{"1", "2"}) || !reflect.DeepEqual(ranks(r), []int{1, 1}) {
		t.Errorf("identical entries share a place, id breaks the order: %v %v", ids(r), ranks(r))
	}
	if len(Rank(nil, ModeGPA, ratingParams)) != 0 {
		t.Error("empty input")
	}
}
