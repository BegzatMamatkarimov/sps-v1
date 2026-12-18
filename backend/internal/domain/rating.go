package domain

import (
	"math"
	"sort"
)

// RatingMode selects what the rating sorts by.
type RatingMode string

const (
	ModeGPA     RatingMode = "gpa"
	ModeGPAPlus RatingMode = "gpa_plus"
)

// RatingParams come from settings.rating.
type RatingParams struct {
	BonusMax  float64 // the largest bonus added to the GPA in mode gpa_plus (bonus_max)
	PointsCap int     // achievement points above this give no extra bonus (points_cap)
}

// Entry is one student in a rating: cumulative GPA and approved achievement points.
type Entry struct {
	StudentID string
	Name      string
	GPA       float64
	Points    int
}

// Ranked is an entry with its place and score.
type Ranked struct {
	Entry
	Rank  int
	Score float64
}

// Score is the GPA in mode gpa, and gpa + bonus_max × min(points, points_cap) / points_cap in mode gpa_plus.
func Score(e Entry, mode RatingMode, p RatingParams) float64 {
	if mode != ModeGPAPlus || p.PointsCap <= 0 {
		return e.GPA
	}
	pts := e.Points
	if pts > p.PointsCap {
		pts = p.PointsCap
	}
	if pts < 0 {
		pts = 0
	}
	return e.GPA + p.BonusMax*float64(pts)/float64(p.PointsCap)
}

const epsilon = 1e-9

func same(a, b float64) bool { return math.Abs(a-b) < epsilon }

// Rank sorts entries by score (descending), then by GPA (descending), then by name. Entries with the same
// score and the same GPA share a place (competition ranking: 1, 2, 2, 4). The input is not modified.
func Rank(entries []Entry, mode RatingMode, p RatingParams) []Ranked {
	out := make([]Ranked, len(entries))
	for i, e := range entries {
		out[i] = Ranked{Entry: e, Score: Score(e, mode, p)}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !same(a.Score, b.Score) {
			return a.Score > b.Score
		}
		if !same(a.GPA, b.GPA) {
			return a.GPA > b.GPA
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.StudentID < b.StudentID
	})
	for i := range out {
		if i > 0 && same(out[i].Score, out[i-1].Score) && same(out[i].GPA, out[i-1].GPA) {
			out[i].Rank = out[i-1].Rank
		} else {
			out[i].Rank = i + 1
		}
	}
	return out
}
