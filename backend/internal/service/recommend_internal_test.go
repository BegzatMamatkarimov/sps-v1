package service

import (
	"reflect"
	"testing"
)

func ptr(n int) *int { return &n }

func TestStrongTags(t *testing.T) {
	tags := map[string][]string{
		"ALG": {"algorithms", "hackathon"},
		"WEB": {"hackathon", "campus"},
		"DM":  {"mathematics"},
	}
	rows := []*OfferingRow{
		{SubjectCode: "ALG", Total: ptr(85)},
		{SubjectCode: "WEB", Total: ptr(97)},
		{SubjectCode: "DM", Total: ptr(48)}, // weak: not strong
		{SubjectCode: "DB", Total: ptr(95)}, // no tags
		{SubjectCode: "OS"},                 // no total yet
	}
	got := strongTags(rows, tags, 80)
	want := map[string]int{"algorithms": 85, "hackathon": 97, "campus": 97}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if len(strongTags(rows, tags, 99)) != 0 {
		t.Error("a stricter limit leaves no strong subject")
	}
}

func TestScoreEvents(t *testing.T) {
	strong := map[string]int{"hackathon": 97, "algorithms": 85, "govtech": 97}
	ev := func(title, start string, tags ...string) EventDTO {
		return EventDTO{Title: title, StartDate: start, Tags: tags}
	}
	events := []EventDTO{
		ev("none", "2027-01-01", "career"),
		ev("one", "2027-02-01", "hackathon"),
		ev("two late", "2027-03-01", "hackathon", "govtech"),
		ev("two early", "2027-01-15", "govtech", "hackathon"),
		ev("algo", "2027-01-20", "algorithms"),
	}
	got := scoreEvents(events, strong, 10)
	var titles []string
	for _, g := range got {
		titles = append(titles, g.Event.Title)
	}
	// 1.94 (earlier start first), 1.94, 0.97, 0.85; the event without a match is dropped
	if want := []string{"two early", "two late", "one", "algo"}; !reflect.DeepEqual(titles, want) {
		t.Fatalf("order %v, want %v", titles, want)
	}
	if got[0].Score != 1.94 || !reflect.DeepEqual(got[0].Matched, []string{"govtech", "hackathon"}) {
		t.Errorf("first %+v", got[0])
	}
	if n := len(scoreEvents(events, strong, 2)); n != 2 {
		t.Errorf("limit: %d rows", n)
	}
	if got := scoreEvents(events, map[string]int{}, 5); len(got) != 0 {
		t.Errorf("no strong subject, no recommendation: %v", got)
	}
}
