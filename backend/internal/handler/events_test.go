package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"sps/internal/service"
	"sps/internal/testutil"
)

// eventEnv has a frozen clock: 2026-06-15.
type eventEnv struct {
	*achEnv
	now time.Time
}

func newEventEnv(t *testing.T) *eventEnv {
	t.Helper()
	e := newAchEnv(t)
	now := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	e.router = NewRouter(Deps{DB: e.app.DB, JWTSecret: testutil.JWTSecret, UploadDir: e.uploadDir, Now: func() time.Time { return now }})
	return &eventEnv{achEnv: e, now: now}
}

func eventBody(title, typ, start, end string, extra string) string {
	b := `{"type":"` + typ + `","title":"` + title + `","organizer":"Org","startDate":"` + start + `","endDate":"` + end + `"`
	if extra != "" {
		b += "," + extra
	}
	return b + "}"
}

func (e *eventEnv) createEvent(t *testing.T, b string) service.EventDTO {
	t.Helper()
	code, raw := e.do(t, "POST", "/api/v1/events", b, e.dean)
	if code != 201 {
		t.Fatalf("create event: %d %s", code, raw)
	}
	var ev service.EventDTO
	_ = json.Unmarshal(raw, &ev)
	return ev
}

func (e *eventEnv) titles(t *testing.T, path string, c *http.Cookie) []string {
	t.Helper()
	code, raw := e.do(t, "GET", path, "", c)
	if code != 200 {
		t.Fatalf("%s: %d %s", path, code, raw)
	}
	var l struct {
		Items []service.EventDTO `json:"items"`
		Total int                `json:"total"`
	}
	_ = json.Unmarshal(raw, &l)
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		out[i] = it.Title
	}
	if l.Total != len(out) {
		t.Errorf("total %d, items %d", l.Total, len(out))
	}
	return out
}

func same(a []string, b ...string) bool { return strings.Join(a, "|") == strings.Join(b, "|") }

func TestUpcomingUsesTheInjectedClock(t *testing.T) {
	e := newEventEnv(t)
	e.createEvent(t, eventBody("Finished yesterday", "OTHER", "2026-06-13", "2026-06-14", ""))
	e.createEvent(t, eventBody("Ends today", "OTHER", "2026-06-14", "2026-06-15", ""))
	e.createEvent(t, eventBody("Starts today", "OTHER", "2026-06-15", "2026-06-15", ""))
	e.createEvent(t, eventBody("Later", "OTHER", "2026-07-01", "2026-07-02", ""))
	e.createEvent(t, eventBody("Soon", "OTHER", "2026-06-20", "2026-06-21", ""))

	// default and when=upcoming: not finished yet (an event ending today still counts), soonest start first
	for _, path := range []string{"/api/v1/events", "/api/v1/events?when=upcoming"} {
		if got := e.titles(t, path, e.student); !same(got, "Ends today", "Starts today", "Soon", "Later") {
			t.Errorf("%s: %v", path, got)
		}
	}
	if got := e.titles(t, "/api/v1/events?when=past", e.student); !same(got, "Finished yesterday") {
		t.Errorf("past: %v", got)
	}
	if got := e.titles(t, "/api/v1/events?when=all", e.student); len(got) != 5 {
		t.Errorf("all: %v", got)
	}
	// the clock decides: a month later the same data looks different
	later := e.now.AddDate(0, 0, 10) // 2026-06-25
	e.router = NewRouter(Deps{DB: e.app.DB, JWTSecret: testutil.JWTSecret, Now: func() time.Time { return later }})
	if got := e.titles(t, "/api/v1/events", e.student); !same(got, "Later") {
		t.Errorf("upcoming ten days later: %v", got)
	}
}

func TestEventFilters(t *testing.T) {
	e := newEventEnv(t)
	e.createEvent(t, eventBody("Steppe Hack", "HACKATHON", "2026-07-01", "2026-07-02", `"organizer":"IT Union","tags":["ai","teams"]`))
	e.createEvent(t, eventBody("Math Olympiad", "OLYMPIAD", "2026-07-03", "2026-07-03", `"organizer":"Math Society","tags":["algebra"]`))
	e.createEvent(t, eventBody("100% Careers day", "OTHER", "2026-07-05", "2026-07-05", `"organizer":"Career Center"`))

	if got := e.titles(t, "/api/v1/events?type=HACKATHON", e.student); !same(got, "Steppe Hack") {
		t.Errorf("type: %v", got)
	}
	for q, want := range map[string]string{
		"steppe": "Steppe Hack", "STEPPE": "Steppe Hack", // title, any case
		"math society": "Math Olympiad",    // organizer
		"algebra":      "Math Olympiad",    // tag
		"100%":         "100% Careers day", // a percent sign is plain text, not a wildcard
	} {
		if got := e.titles(t, "/api/v1/events?q="+url.QueryEscape(q), e.student); !same(got, want) {
			t.Errorf("q=%s: %v, want %s", q, got, want)
		}
	}
	if got := e.titles(t, "/api/v1/events?q=nothing-like-this", e.student); len(got) != 0 {
		t.Errorf("no match: %v", got)
	}
	if got := e.titles(t, "/api/v1/events?q=_", e.student); len(got) != 0 {
		t.Errorf("an underscore is plain text: %v", got)
	}
	for _, bad := range []string{"?type=CHESS", "?when=yesterday"} {
		if code, _ := e.do(t, "GET", "/api/v1/events"+bad, "", e.student); code != 422 {
			t.Errorf("%s: %d", bad, code)
		}
	}
}

func TestEventValidation(t *testing.T) {
	e := newEventEnv(t)
	cases := []struct {
		name, body, field, code string
	}{
		{"end before start", eventBody("T", "OTHER", "2026-07-05", "2026-07-04", ""), "endDate", "out_of_range"},
		{"deadline after the start", eventBody("T", "OTHER", "2026-07-05", "2026-07-06", `"registrationDeadline":"2026-07-06"`), "registrationDeadline", "out_of_range"},
		{"url must be https", eventBody("T", "OTHER", "2026-07-05", "2026-07-06", `"url":"http://example.com"`), "url", "invalid"},
		{"too many tags", eventBody("T", "OTHER", "2026-07-05", "2026-07-06", `"tags":["1","2","3","4","5","6","7","8","9"]`), "tags", "out_of_range"},
		{"title too long", eventBody(strings.Repeat("x", 161), "OTHER", "2026-07-05", "2026-07-06", ""), "title", "too_long"},
		{"organizer required", `{"type":"OTHER","title":"T","startDate":"2026-07-05","endDate":"2026-07-06"}`, "organizer", "required"},
		{"unknown type", eventBody("T", "PARTY", "2026-07-05", "2026-07-06", ""), "type", "invalid"},
		{"bad date", eventBody("T", "OTHER", "5 July", "2026-07-06", ""), "startDate", "invalid"},
	}
	for _, c := range cases {
		code, raw := e.do(t, "POST", "/api/v1/events", c.body, e.dean)
		var b errBody
		_ = json.Unmarshal(raw, &b)
		if code != 422 || b.Error.Fields[c.field] != c.code {
			t.Errorf("%s: %d %s", c.name, code, raw)
		}
	}
	// a one-day event and a deadline on the start day are fine
	e.createEvent(t, eventBody("One day", "OTHER", "2026-07-05", "2026-07-05", `"registrationDeadline":"2026-07-05"`))
}

func TestEventWriteRolesAndRoundTrip(t *testing.T) {
	e := newEventEnv(t)
	b := eventBody("Hack", "HACKATHON", "2026-07-01", "2026-07-02", `"description":"D","registrationDeadline":"2026-06-25","url":"https://hack.example.kz","tags":["ai"],"isOnline":false,"city":"Astana"`)
	for name, c := range map[string]*http.Cookie{"student": e.student, "teacher": e.teacher, "advisor": e.advisor} {
		if code, _ := e.do(t, "POST", "/api/v1/events", b, c); code != 403 {
			t.Errorf("%s may not create: %d", name, code)
		}
	}
	ev := e.createEvent(t, b)
	if ev.City == nil || *ev.City != "Astana" || ev.RegistrationDeadline == nil || *ev.RegistrationDeadline != "2026-06-25" ||
		ev.URL == nil || len(ev.Tags) != 1 || ev.Description != "D" || ev.IsOnline {
		t.Errorf("created: %+v", ev)
	}
	// every role can read it
	for name, c := range map[string]*http.Cookie{"student": e.student, "teacher": e.teacher, "advisor": e.advisor, "dean": e.dean} {
		if code, _ := e.do(t, "GET", "/api/v1/events/"+ev.ID, "", c); code != 200 {
			t.Errorf("%s: %d", name, code)
		}
	}
	// patching: online drops the city
	code, raw := e.do(t, "PATCH", "/api/v1/events/"+ev.ID, eventBody("Hack online", "HACKATHON", "2026-07-01", "2026-07-02", `"isOnline":true,"city":"Astana"`), e.dean)
	var upd service.EventDTO
	_ = json.Unmarshal(raw, &upd)
	if code != 200 || upd.Title != "Hack online" || !upd.IsOnline || upd.City != nil || upd.RegistrationDeadline != nil {
		t.Errorf("patch: %d %s", code, raw)
	}
	if code, _ := e.do(t, "PATCH", "/api/v1/events/"+ev.ID, b, e.student); code != 403 {
		t.Errorf("student patch: %d", code)
	}
	if code, _ := e.do(t, "GET", "/api/v1/events/not-a-uuid", "", e.student); code != 404 {
		t.Errorf("malformed id: %d", code)
	}
}

func TestDeletingAnEventKeepsTheAchievements(t *testing.T) {
	e := newEventEnv(t)
	ev := e.createEvent(t, eventBody("Hack", "HACKATHON", "2026-05-01", "2026-05-02", ""))
	a := e.create(t, e.student, `{"type":"OLYMPIAD","title":"T","date":"2026-05-10","level":"PRIZE","eventId":"`+ev.ID+`"}`)
	if a.EventID == nil || *a.EventID != ev.ID {
		t.Fatalf("event link: %+v", a.EventID)
	}
	if code, _ := e.do(t, "DELETE", "/api/v1/events/"+ev.ID, "", e.student); code != 403 {
		t.Errorf("student delete: %d", code)
	}
	if code, _ := e.do(t, "DELETE", "/api/v1/events/"+ev.ID, "", e.dean); code != 204 {
		t.Fatalf("dean delete: %d", code)
	}
	if code, _ := e.do(t, "GET", "/api/v1/events/"+ev.ID, "", e.dean); code != 404 {
		t.Errorf("deleted event: %d", code)
	}
	var link *string
	if err := e.app.DB.QueryRow(context.Background(), "select event_id::text from achievements where id = $1", a.ID).Scan(&link); err != nil {
		t.Fatal(err)
	}
	if link != nil {
		t.Errorf("the achievement still points at the deleted event: %s", *link)
	}
}
