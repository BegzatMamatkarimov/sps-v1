package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type slotBody struct {
	ID         string  `json:"id"`
	OfferingID string  `json:"offeringId"`
	Weekday    int     `json:"weekday"`
	StartsAt   string  `json:"startsAt"`
	EndsAt     string  `json:"endsAt"`
	Room       *string `json:"room"`
	Date       string  `json:"date"`
	Subject    struct {
		Code string `json:"code"`
	} `json:"subject"`
}

type slotList struct {
	Items []slotBody `json:"items"`
}

type weekBody struct {
	WeekStart string     `json:"weekStart"`
	Items     []slotBody `json:"items"`
}

// scheduleEnv has two groups, two teachers and four offerings of one current semester:
//
//	o1: A / G1 / T1   o2: B / G1 / T2   o3: A / G2 / T1   o4: B / G2 / T2
type scheduleEnv struct {
	*structEnv
	do             func(method, path, body string) *httptest.ResponseRecorder
	o1, o2, o3, o4 string
	g1, g2, t1, t2 string
	sem            string
}

func newScheduleEnv(t *testing.T) *scheduleEnv {
	t.Helper()
	e, do := newStructEnv(t)
	s := &scheduleEnv{structEnv: e, do: do, g1: e.m.GroupID, t1: e.m.TeacherID}
	s.sem = decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"2026 Autumn","startDate":"2026-09-07","endDate":"2026-12-20","isCurrent":true}`)).ID
	s.g2 = decodeJSON[idBody](t, do("POST", "/dean/groups", `{"name":"IS-23-2","course":2}`)).ID
	w := do("POST", "/dean/users", `{"email":"teacher2@demo.kz","fullName":"Second Teacher","role":"TEACHER"}`)
	if w.Code != 201 {
		t.Fatalf("second teacher: %d %s", w.Code, w.Body.String())
	}
	s.t2 = decodeJSON[struct {
		User idBody `json:"user"`
	}](t, w).User.ID
	subA := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"AAA","name":"Subject A","credits":3}`)).ID
	subB := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"BBB","name":"Subject B","credits":3}`)).ID
	mk := func(sub, g, tc string) string {
		w := do("POST", "/dean/offerings", `{"subjectId":"`+sub+`","groupId":"`+g+`","teacherId":"`+tc+`","semesterId":"`+s.sem+`"}`)
		if w.Code != 201 {
			t.Fatalf("offering: %d %s", w.Code, w.Body.String())
		}
		return decodeJSON[idBody](t, w).ID
	}
	s.o1, s.o2, s.o3, s.o4 = mk(subA, s.g1, s.t1), mk(subB, s.g1, s.t2), mk(subA, s.g2, s.t1), mk(subB, s.g2, s.t2)
	return s
}

func slotJSON(offering string, weekday int, from, to, room string) string {
	r := ""
	if room != "" {
		r = `,"room":"` + room + `"`
	}
	return `{"offeringId":"` + offering + `","weekday":` + itoa(weekday) + `,"startsAt":"` + from + `","endsAt":"` + to + `"` + r + `}`
}

func TestScheduleCreateReadUpdateDelete(t *testing.T) {
	e := newScheduleEnv(t)
	w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 1, "09:00", "10:30", " A-101 "))
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	s := decodeJSON[slotBody](t, w)
	if s.Weekday != 1 || s.StartsAt != "09:00" || s.EndsAt != "10:30" || s.Room == nil || *s.Room != "A-101" || s.Subject.Code != "AAA" {
		t.Fatalf("slot: %+v", s)
	}
	// a slot of another group and teacher on another day is fine, and the room may be empty
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o4, 2, "09:00", "10:30", "")); w.Code != 201 {
		t.Fatalf("second slot: %d %s", w.Code, w.Body.String())
	}
	var all slotList
	for _, c := range []struct {
		q string
		n int
	}{{"", 2}, {"?groupId=" + e.g1, 1}, {"?teacherId=" + e.t2, 1}, {"?groupId=" + e.g1 + "&teacherId=" + e.t2, 0}} {
		all = decodeJSON[slotList](t, e.do("GET", "/dean/schedule"+c.q, ""))
		if len(all.Items) != c.n {
			t.Errorf("list %q: %d slots, want %d", c.q, len(all.Items), c.n)
		}
	}
	// a slot may be edited without colliding with itself
	if w := e.do("PATCH", "/dean/schedule/"+s.ID, slotJSON(e.o1, 1, "09:30", "11:00", "A-101")); w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	if w := e.do("DELETE", "/dean/schedule/"+s.ID, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := e.do("DELETE", "/dean/schedule/"+s.ID, ""); w.Code != 404 {
		t.Fatalf("delete twice: %d", w.Code)
	}
	if w := e.do("PATCH", "/dean/schedule/"+s.ID, slotJSON(e.o1, 1, "09:00", "10:00", "")); w.Code != 404 {
		t.Fatalf("patch a deleted slot: %d", w.Code)
	}
}

func TestScheduleOverlapsAreConflicts(t *testing.T) {
	e := newScheduleEnv(t)
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 3, "10:00", "11:30", "R-1")); w.Code != 201 {
		t.Fatalf("base slot: %d %s", w.Code, w.Body.String())
	}
	cases := []struct {
		name, body, blocker string
	}{
		{"the same group", slotJSON(e.o2, 3, "11:00", "12:00", "R-2"), "group"},     // o2: G1 with another teacher
		{"the same teacher", slotJSON(e.o3, 3, "10:30", "12:00", "R-2"), "teacher"}, // o3: T1 with another group
		{"the same room, in any case", slotJSON(e.o4, 3, "09:00", "10:30", " r-1 "), "room"},
		{"a slot inside another", slotJSON(e.o2, 3, "10:15", "10:45", ""), "group"},
	}
	for _, c := range cases {
		w := e.do("POST", "/dean/schedule", c.body)
		if w.Code != 409 {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body.String())
			continue
		}
		if b := decodeJSON[conflictBody](t, w); b.Error.Blockers[c.blocker] < 1 {
			t.Errorf("%s: blockers %v", c.name, b.Error.Blockers)
		}
	}
	// back to back is not an overlap, another day is free, and an empty room never clashes
	for name, body := range map[string]string{
		"back to back":      slotJSON(e.o2, 3, "11:30", "13:00", ""),
		"another weekday":   slotJSON(e.o3, 4, "10:00", "11:30", "R-1"),
		"no room at all":    slotJSON(e.o4, 5, "10:00", "11:30", ""),
		"no room, same day": slotJSON(e.o4, 5, "11:30", "12:30", ""),
	} {
		if w := e.do("POST", "/dean/schedule", body); w.Code != 201 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	// moving a slot onto another one is refused too
	other := decodeJSON[slotBody](t, e.do("POST", "/dean/schedule", slotJSON(e.o2, 6, "08:00", "09:00", "")))
	if w := e.do("PATCH", "/dean/schedule/"+other.ID, slotJSON(e.o2, 3, "10:30", "11:00", "")); w.Code != 409 {
		t.Errorf("patch onto an overlap: %d %s", w.Code, w.Body.String())
	}
}

func TestScheduleOverlapsStayInsideOneSemester(t *testing.T) {
	e := newScheduleEnv(t)
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 1, "09:00", "10:00", "R-1")); w.Code != 201 {
		t.Fatal(w.Body.String())
	}
	// the same group, teacher and room in another semester do not collide
	sem2 := decodeJSON[idBody](t, e.do("POST", "/dean/semesters", `{"name":"2027 Spring","startDate":"2027-02-01","endDate":"2027-06-01"}`)).ID
	subC := decodeJSON[idBody](t, e.do("POST", "/dean/subjects", `{"code":"CCC","name":"Subject C","credits":3}`)).ID
	o := decodeJSON[idBody](t, e.do("POST", "/dean/offerings", `{"subjectId":"`+subC+`","groupId":"`+e.g1+`","teacherId":"`+e.t1+`","semesterId":"`+sem2+`"}`))
	if w := e.do("POST", "/dean/schedule", slotJSON(o.ID, 1, "09:00", "10:00", "R-1")); w.Code != 201 {
		t.Fatalf("another semester: %d %s", w.Code, w.Body.String())
	}
	// the dean's list shows the current semester only, unless asked
	if n := len(decodeJSON[slotList](t, e.do("GET", "/dean/schedule", "")).Items); n != 1 {
		t.Errorf("current semester: %d slots", n)
	}
	if n := len(decodeJSON[slotList](t, e.do("GET", "/dean/schedule?semesterId="+sem2, "")).Items); n != 1 {
		t.Errorf("chosen semester: %d slots", n)
	}
}

func TestScheduleValidation(t *testing.T) {
	e := newScheduleEnv(t)
	cases := map[string]string{
		"weekday 0":             slotJSON(e.o1, 0, "09:00", "10:00", ""),
		"weekday 7":             slotJSON(e.o1, 7, "09:00", "10:00", ""),
		"ends before it starts": slotJSON(e.o1, 1, "10:00", "09:00", ""),
		"zero length":           slotJSON(e.o1, 1, "10:00", "10:00", ""),
		"not a time":            slotJSON(e.o1, 1, "9am", "10:00", ""),
		"hour 24":               slotJSON(e.o1, 1, "09:00", "24:30", ""),
		"unknown offering":      slotJSON("00000000-0000-4000-8000-000000000000", 1, "09:00", "10:00", ""),
		"room too long":         slotJSON(e.o1, 1, "09:00", "10:00", strings.Repeat("x", 41)),
	}
	for name, body := range cases {
		if w := e.do("POST", "/dean/schedule", body); w.Code != 422 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	if w := e.do("GET", "/dean/schedule?groupId=nope", ""); w.Code != 422 {
		t.Errorf("a bad group id: %d", w.Code)
	}
}

func TestScheduleGoesWithItsOffering(t *testing.T) {
	e := newScheduleEnv(t)
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 1, "09:00", "10:00", "")); w.Code != 201 {
		t.Fatal(w.Body.String())
	}
	if w := e.do("DELETE", "/dean/offerings/"+e.o1, ""); w.Code != 204 {
		t.Fatalf("an offering with only slots can be deleted: %d %s", w.Code, w.Body.String())
	}
	if n := len(decodeJSON[slotList](t, e.do("GET", "/dean/schedule", "")).Items); n != 0 {
		t.Errorf("%d slots left", n)
	}
}

func TestScheduleMeIsScopedToTheCaller(t *testing.T) {
	e := newScheduleEnv(t)
	for _, b := range []string{
		slotJSON(e.o1, 1, "09:00", "10:30", "R-1"), // G1, T1
		slotJSON(e.o2, 3, "09:00", "10:30", "R-2"), // G1, T2
		slotJSON(e.o3, 4, "11:00", "12:30", "R-3"), // G2, T1
		slotJSON(e.o4, 5, "09:00", "10:30", "R-4"), // G2, T2
	} {
		if w := e.do("POST", "/dean/schedule", b); w.Code != 201 {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
	get := func(email, query string) (int, weekBody) {
		w := e.do2(t, email, "/schedule/me"+query)
		var out weekBody
		if w.Code == 200 {
			out = decodeJSON[weekBody](t, w)
		}
		return w.Code, out
	}
	// student@demo.kz is in IS-23-1: the two slots of that group, none of the other group
	code, wk := get("student@demo.kz", "?weekStart=2026-10-14") // a Wednesday
	if code != 200 || len(wk.Items) != 2 {
		t.Fatalf("student: %d %+v", code, wk)
	}
	if wk.WeekStart != "2026-10-12" { // the Monday of that week
		t.Errorf("weekStart %s", wk.WeekStart)
	}
	if wk.Items[0].Weekday != 1 || wk.Items[0].Date != "2026-10-12" || wk.Items[1].Weekday != 3 || wk.Items[1].Date != "2026-10-14" {
		t.Errorf("dates: %+v", wk.Items)
	}
	// the student's cards carry no group at all (not an empty one); the teacher's do
	if raw := e.do2(t, "student@demo.kz", "/schedule/me?weekStart=2026-10-14").Body.String(); strings.Contains(raw, `"group"`) {
		t.Errorf("student view names a group: %s", raw)
	}
	if raw := e.do2(t, "teacher@demo.kz", "/schedule/me?weekStart=2026-10-14").Body.String(); !strings.Contains(raw, `"group":{"id":`) {
		t.Errorf("teacher view lacks the group: %s", raw)
	}
	// teacher@demo.kz teaches o1 and o3 (two groups)
	code, wk = get("teacher@demo.kz", "?weekStart=2026-10-18") // a Sunday belongs to the week before it
	if code != 200 || len(wk.Items) != 2 || wk.WeekStart != "2026-10-12" {
		t.Fatalf("teacher: %d %+v", code, wk)
	}
	for _, email := range []string{"advisor@demo.kz", "dean@demo.kz"} {
		if code, _ := get(email, ""); code != 403 {
			t.Errorf("%s: %d", email, code)
		}
	}
	if code, _ := get("student@demo.kz", "?weekStart=tomorrow"); code != 422 {
		t.Errorf("a bad weekStart: %d", code)
	}
	// with no weekStart the current week is used
	if code, wk := get("student@demo.kz", ""); code != 200 || wk.WeekStart == "" {
		t.Errorf("default week: %d %+v", code, wk)
	}
}

// do2 calls an endpoint as the user with the given e-mail (all demo passwords are demo1234).
func (s *scheduleEnv) do2(t *testing.T, email, path string) *httptest.ResponseRecorder {
	t.Helper()
	return s.authEnv.do(t, "GET", "/api/v1"+path, "", s.login(t, email, "demo1234"))
}

func TestScheduleRoomsCompareCyrillicWithoutCase(t *testing.T) {
	e := newScheduleEnv(t)
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 2, "09:00", "10:00", "Ауд. 101")); w.Code != 201 {
		t.Fatalf("base: %d %s", w.Code, w.Body.String())
	}
	w := e.do("POST", "/dean/schedule", slotJSON(e.o4, 2, "09:30", "10:30", "ауд. 101"))
	if w.Code != 409 || decodeJSON[conflictBody](t, w).Error.Blockers["room"] < 1 {
		t.Fatalf("a room in another case: %d %s", w.Code, w.Body.String())
	}
}

func TestScheduleConcurrentCollidingWritesLetOneWin(t *testing.T) {
	e := newScheduleEnv(t)
	codes := make(chan int, 6)
	for i := 0; i < 6; i++ {
		go func() {
			// o1 and o2 share the group G1, so any two of these collide
			off := e.o1
			if i%2 == 1 {
				off = e.o2
			}
			codes <- e.do("POST", "/dean/schedule", slotJSON(off, 4, "09:00", "10:00", "")).Code
		}()
	}
	created, refused := 0, 0
	for i := 0; i < 6; i++ {
		switch c := <-codes; c {
		case 201:
			created++
		case 409:
			refused++
		default:
			t.Errorf("unexpected %d", c)
		}
	}
	if created != 1 || refused != 5 {
		t.Fatalf("created %d, refused %d", created, refused)
	}
}

func TestScheduleFiltersAndBadIDs(t *testing.T) {
	e := newScheduleEnv(t)
	e.do("POST", "/dean/schedule", slotJSON(e.o1, 1, "09:00", "10:00", "")) // G1, T1
	e.do("POST", "/dean/schedule", slotJSON(e.o4, 2, "09:00", "10:00", "")) // G2, T2
	count := func(q string) int { return len(decodeJSON[slotList](t, e.do("GET", "/dean/schedule"+q, "")).Items) }
	if n := count("?groupId=" + e.g2); n != 1 {
		t.Errorf("group G2: %d", n)
	}
	if n := count("?teacherId=" + e.t1); n != 1 {
		t.Errorf("teacher T1: %d", n)
	}
	for _, q := range []string{"?groupId=nope", "?teacherId=nope", "?semesterId=nope"} {
		if w := e.do("GET", "/dean/schedule"+q, ""); w.Code != 422 {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
}

func TestMovingAnOfferingWithLessonsIsBlocked(t *testing.T) {
	e := newScheduleEnv(t)
	if w := e.do("POST", "/dean/schedule", slotJSON(e.o1, 1, "09:00", "10:00", "")); w.Code != 201 {
		t.Fatalf("slot: %d", w.Code)
	}
	body := func(group, teacher string) string {
		var o struct{ Subject struct{ ID string } }
		for _, it := range decodeJSON[struct {
			Items []struct {
				ID      string
				Subject struct{ ID string }
			}
		}](t, e.do("GET", "/dean/offerings", "")).Items {
			if it.ID == e.o1 {
				o.Subject.ID = it.Subject.ID
			}
		}
		return `{"subjectId":"` + o.Subject.ID + `","groupId":"` + group + `","teacherId":"` + teacher + `","semesterId":"` + e.sem + `"}`
	}
	// another teacher or another group would re-check every lesson: the dean removes them first
	for _, b := range []string{body(e.g1, e.t2), body(e.g2, e.t1)} {
		w := e.do("PATCH", "/dean/offerings/"+e.o1, b)
		if w.Code != 409 || decodeJSON[conflictBody](t, w).Error.Blockers["schedule"] != 1 {
			t.Errorf("move: %d %s", w.Code, w.Body.String())
		}
	}
	// the same group, teacher and semester is still a plain save
	if w := e.do("PATCH", "/dean/offerings/"+e.o1, body(e.g1, e.t1)); w.Code != 200 {
		t.Errorf("unchanged: %d %s", w.Code, w.Body.String())
	}
	// an offering without lessons moves freely
	if w := e.do("PATCH", "/dean/offerings/"+e.o4, body2(t, e, e.o4, e.g2, e.t1)); w.Code != 200 {
		t.Errorf("no lessons: %d %s", w.Code, w.Body.String())
	}
}

func body2(t *testing.T, e *scheduleEnv, offering, group, teacher string) string {
	t.Helper()
	for _, it := range decodeJSON[struct {
		Items []struct {
			ID      string
			Subject struct{ ID string }
		}
	}](t, e.do("GET", "/dean/offerings", "")).Items {
		if it.ID == offering {
			return `{"subjectId":"` + it.Subject.ID + `","groupId":"` + group + `","teacherId":"` + teacher + `","semesterId":"` + e.sem + `"}`
		}
	}
	t.Fatal("no offering")
	return ""
}
