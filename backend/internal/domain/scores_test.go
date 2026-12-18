package domain

import "testing"

func f(v float64) *float64 { return &v }

var defaultWeights = Weights{RK1: 0.3, RK2: 0.3, Exam: 0.4}

// defaultScale is docs/data-model.md#defaults.
func defaultScale(t *testing.T) Scale {
	t.Helper()
	s, err := NewScale([]ScaleRow{
		{95, 100, "A", 4.00}, {90, 94, "A-", 3.67}, {85, 89, "B+", 3.33}, {80, 84, "B", 3.00},
		{75, 79, "B-", 2.67}, {70, 74, "C+", 2.33}, {65, 69, "C", 2.00}, {60, 64, "C-", 1.67},
		{55, 59, "D+", 1.33}, {50, 54, "D", 1.00}, {25, 49, "FX", 0.50}, {0, 24, "F", 0.00},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTotal(t *testing.T) {
	cases := []struct {
		name          string
		rk1, rk2, exm *float64
		want          *int
	}{
		{"missing RK1", nil, f(80), f(80), nil},
		{"missing RK2", f(80), nil, f(80), nil},
		{"missing exam", f(80), f(80), nil, nil},
		{"nothing", nil, nil, nil, nil},
		{"all zero", f(0), f(0), f(0), intp(0)},
		{"all 100", f(100), f(100), f(100), intp(100)},
		{"above half", f(84), f(85), f(85), intp(85)},                // 25.2 + 25.5 + 34 = 84.7
		{"exact half: 84.5 -> 85", f(80), f(80), f(91.25), intp(85)}, // 24 + 24 + 36.5
		{"just below half", f(80), f(80), f(80.5), intp(80)},         // 80.2 -> 80
		{"golden ALG", f(90), f(85), f(82), intp(85)},
		{"golden DB", f(70), f(76), f(60), intp(68)},
		{"golden WEB", f(96), f(100), f(95), intp(97)},
		{"golden DM", f(50), f(56), f(40), intp(48)},
		{"decimal inputs", f(72.5), f(80.25), f(66.75), intp(73)}, // 21.75 + 24.075 + 26.7 = 72.525
	}
	for _, c := range cases {
		got := Total(c.rk1, c.rk2, c.exm, defaultWeights)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: got %v, want %v", c.name, deref(got), deref(c.want))
		}
	}
}

func TestTotalHalfUpExactly(t *testing.T) {
	// weights 0.5/0.5/0: (84 + 85) / 2 = 84.5 must give 85, not 84 (banker's rounding)
	got := Total(f(84), f(85), f(0), Weights{RK1: 0.5, RK2: 0.5})
	if got == nil || *got != 85 {
		t.Fatalf("got %v", deref(got))
	}
	got = Total(f(0), f(0), f(0), Weights{RK1: 0.5, RK2: 0.5, Exam: 0})
	if got == nil || *got != 0 {
		t.Fatalf("zero: %v", deref(got))
	}
}

func TestScaleLookupBoundaries(t *testing.T) {
	s := defaultScale(t)
	cases := []struct {
		total  int
		letter string
		points float64
	}{
		{100, "A", 4}, {95, "A", 4}, {94, "A-", 3.67}, {90, "A-", 3.67}, {89, "B+", 3.33}, {85, "B+", 3.33},
		{84, "B", 3}, {80, "B", 3}, {79, "B-", 2.67}, {75, "B-", 2.67}, {74, "C+", 2.33}, {70, "C+", 2.33},
		{69, "C", 2}, {65, "C", 2}, {64, "C-", 1.67}, {60, "C-", 1.67}, {59, "D+", 1.33}, {55, "D+", 1.33},
		{54, "D", 1}, {50, "D", 1}, {49, "FX", 0.5}, {25, "FX", 0.5}, {24, "F", 0}, {0, "F", 0},
		// golden
		{85, "B+", 3.33}, {68, "C", 2}, {97, "A", 4}, {48, "FX", 0.5},
	}
	for _, c := range cases {
		letter, points, ok := s.Lookup(c.total)
		if !ok || letter != c.letter || points != c.points {
			t.Errorf("total %d: got %s %.2f (ok=%v), want %s %.2f", c.total, letter, points, ok, c.letter, c.points)
		}
	}
	for _, out := range []int{-1, 101} {
		if _, _, ok := s.Lookup(out); ok {
			t.Errorf("total %d must not be found", out)
		}
	}
}

func TestNewScaleValidation(t *testing.T) {
	good := []ScaleRow{{0, 49, "F", 0}, {50, 100, "P", 1}}
	if s, err := NewScale([]ScaleRow{good[1], good[0]}); err != nil || s[0].Min != 0 {
		t.Fatalf("unsorted input must be sorted: %v %v", s, err)
	}
	bad := map[string][]ScaleRow{
		"empty":              nil,
		"gap":                {{0, 40, "F", 0}, {50, 100, "P", 1}},
		"overlap":            {{0, 50, "F", 0}, {50, 100, "P", 1}},
		"does not start 0":   {{10, 100, "P", 1}},
		"does not reach 100": {{0, 90, "P", 1}},
		"max below min":      {{0, 49, "F", 0}, {60, 50, "X", 1}, {50, 100, "P", 1}},
	}
	for name, rows := range bad {
		if _, err := NewScale(rows); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func intp(v int) *int { return &v }

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
