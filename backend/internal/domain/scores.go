// Package domain holds the pure calculations of the system: scores, GPA, attendance, risk, rating.
// No database, no HTTP, no imports from other internal packages. Parameters are passed in.
package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Weights are the weights of the three grade components (settings.score_weights).
type Weights struct {
	RK1, RK2, Exam float64
}

// roundHalfUp rounds to the nearest integer, halves up (84.5 -> 85). The tiny epsilon absorbs binary
// floating point noise of weighted sums such as 0.3*85 + 0.3*84 + 0.4*85.
func roundHalfUp(v float64) int {
	return int(math.Floor(v + 0.5 + 1e-9))
}

// Total is the total score of an offering: the weighted sum rounded half-up to an integer.
// It exists only when all three components are present.
func Total(rk1, rk2, exam *float64, w Weights) *int {
	if rk1 == nil || rk2 == nil || exam == nil {
		return nil
	}
	t := roundHalfUp(w.RK1**rk1 + w.RK2**rk2 + w.Exam**exam)
	return &t
}

// ScaleRow is one row of grade_scale: totals Min..Max (inclusive) give Letter and Points.
type ScaleRow struct {
	Min, Max int
	Letter   string
	Points   float64
}

// Scale is a validated grade scale covering 0..100 without gaps or overlaps, sorted by Min.
type Scale []ScaleRow

// NewScale validates the rows and returns them sorted.
func NewScale(rows []ScaleRow) (Scale, error) {
	if len(rows) == 0 {
		return nil, errors.New("grade scale is empty")
	}
	s := append(Scale(nil), rows...)
	sort.Slice(s, func(i, j int) bool { return s[i].Min < s[j].Min })
	next := 0
	for _, r := range s {
		switch {
		case r.Max < r.Min:
			return nil, fmt.Errorf("grade scale row %q: max %d is below min %d", r.Letter, r.Max, r.Min)
		case r.Min > next:
			return nil, fmt.Errorf("grade scale has a gap: %d..%d is not covered", next, r.Min-1)
		case r.Min < next:
			return nil, fmt.Errorf("grade scale rows overlap at %d", r.Min)
		}
		next = r.Max + 1
	}
	if next != 101 {
		return nil, fmt.Errorf("grade scale must end at 100, it ends at %d", next-1)
	}
	return s, nil
}

// Lookup returns the letter and points of a total; ok is false for a total outside 0..100.
func (s Scale) Lookup(total int) (letter string, points float64, ok bool) {
	for _, r := range s {
		if total >= r.Min && total <= r.Max {
			return r.Letter, r.Points, true
		}
	}
	return "", 0, false
}
