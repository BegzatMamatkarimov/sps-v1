package service

import (
	"context"
	"fmt"
	"math"
	"sort"

	"sps/internal/auth"
	"sps/internal/store"
)

// Recommender suggests upcoming events to a student: an event fits when its tags meet the tags of the
// subjects the student is strong in. It never reads another student's data: the student is the actor.
type Recommender struct {
	q      *store.Queries
	perf   *Performance
	events *Events
}

func NewRecommender(q *store.Queries, perf *Performance, events *Events) *Recommender {
	return &Recommender{q: q, perf: perf, events: events}
}

// RecommendedDTO is an event with its score and the tags that matched.
type RecommendedDTO struct {
	Event   EventDTO `json:"event"`
	Score   float64  `json:"score"`
	Matched []string `json:"matched"`
}

// RecommendConfig is the `recommend` setting: a subject is strong from StrongMin points, at most Limit events
// are returned.
type RecommendConfig struct {
	StrongMin float64
	Limit     int
}

func (s *Recommender) config(ctx context.Context) (RecommendConfig, error) {
	rows, err := s.q.ListSettings(ctx)
	if err != nil {
		return RecommendConfig{}, fmt.Errorf("load settings: %w", err)
	}
	raw := make(map[string][]byte, len(rows))
	for _, r := range rows {
		raw[r.Key] = r.Value
	}
	v, err := readSetting(raw, "recommend")
	if err != nil {
		return RecommendConfig{}, err
	}
	return RecommendConfig{StrongMin: v["strong_min"], Limit: int(v["limit"])}, nil
}

// strongTags maps every tag of a strong subject to the student's best total in a subject that carries it.
func strongTags(rows []*OfferingRow, tagsOf map[string][]string, strongMin float64) map[string]int {
	out := map[string]int{}
	for _, o := range rows {
		if o.Total == nil || float64(*o.Total) < strongMin {
			continue
		}
		for _, tag := range tagsOf[o.SubjectCode] {
			if *o.Total > out[tag] {
				out[tag] = *o.Total
			}
		}
	}
	return out
}

// scoreEvents ranks events by Σ over matched tags of (best total in a subject with that tag) / 100, so a tag
// of a subject finished with 95 weighs more than one finished with 80. Events without a match are dropped.
// Ties: the earlier start, then the title. At most limit rows.
func scoreEvents(events []EventDTO, strong map[string]int, limit int) []RecommendedDTO {
	var out []RecommendedDTO
	for _, e := range events {
		var score float64
		matched := []string{}
		for _, tag := range e.Tags {
			if best, ok := strong[tag]; ok {
				score += float64(best) / 100
				matched = append(matched, tag)
			}
		}
		if len(matched) == 0 {
			continue
		}
		sort.Strings(matched)
		out = append(out, RecommendedDTO{Event: e, Score: math.Round(score*100) / 100, Matched: matched})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Event.StartDate != b.Event.StartDate {
			return a.Event.StartDate < b.Event.StartDate
		}
		return a.Event.Title < b.Event.Title
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// ForStudent returns the recommendations of the acting student.
func (s *Recommender) ForStudent(ctx context.Context, a auth.Actor) ([]RecommendedDTO, error) {
	if err := requireStudent(a); err != nil {
		return nil, err
	}
	cfg, err := s.config(ctx)
	if err != nil {
		return nil, err
	}
	_, snap, err := s.perf.snapshotOf(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	tagRows, err := s.q.ListSubjectTags(ctx)
	if err != nil {
		return nil, err
	}
	tagsOf := make(map[string][]string, len(tagRows))
	for _, r := range tagRows {
		tagsOf[r.Code] = r.Tags
	}
	strong := strongTags(snap.Offerings, tagsOf, cfg.StrongMin)
	if len(strong) == 0 {
		return []RecommendedDTO{}, nil
	}
	upcoming, err := s.events.List(ctx, "", "upcoming", "")
	if err != nil {
		return nil, err
	}
	out := scoreEvents(upcoming, strong, cfg.Limit)
	if out == nil {
		out = []RecommendedDTO{}
	}
	return out, nil
}
