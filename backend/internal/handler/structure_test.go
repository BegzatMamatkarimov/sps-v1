package handler

import (
	"net/http/httptest"
	"testing"

	"sps/internal/testutil"
)

type structEnv struct {
	*authEnv
	m    testutil.Minimal
	dean string
}

func newStructEnv(t *testing.T) (*structEnv, func(method, path, body string) *httptest.ResponseRecorder) {
	t.Helper()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	e := &authEnv{app: app, router: NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})}
	cookie := e.login(t, "dean@demo.kz", "demo1234")
	do := func(method, path, body string) *httptest.ResponseRecorder {
		return e.do(t, method, "/api/v1"+path, body, cookie)
	}
	return &structEnv{authEnv: e, m: m}, do
}

type idBody struct {
	ID        string `json:"id"`
	IsCurrent bool   `json:"isCurrent"`
}

type conflictBody struct {
	Error struct {
		Code     string         `json:"code"`
		Blockers map[string]int `json:"blockers"`
	} `json:"error"`
}

func TestStructureGroups(t *testing.T) {
	e, do := newStructEnv(t)
	w := do("POST", "/dean/groups", `{"name":"IS-24-1","course":2,"advisorId":"`+e.m.AdvisorID+`"}`)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	g := decodeJSON[idBody](t, w)
	if w := do("POST", "/dean/groups", `{"name":"IS-24-1","course":2}`); w.Code != 409 {
		t.Fatalf("duplicate name: %d", w.Code)
	}
	// only an ADVISOR can advise a group; an unknown user is invalid too
	for _, id := range []string{e.m.TeacherID, "00000000-0000-4000-8000-000000000000"} {
		if w := do("PATCH", "/dean/groups/"+g.ID, `{"name":"IS-24-1","course":2,"advisorId":"`+id+`"}`); w.Code != 422 {
			t.Fatalf("advisor %s: %d", id, w.Code)
		}
	}
	if w := do("PATCH", "/dean/groups/"+g.ID, `{"name":"IS-24-2","course":3}`); w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	if w := do("DELETE", "/dean/groups/"+g.ID, ""); w.Code != 204 {
		t.Fatalf("delete empty group: %d", w.Code)
	}
	if w := do("DELETE", "/dean/groups/"+g.ID, ""); w.Code != 404 {
		t.Fatalf("delete twice: %d", w.Code)
	}
	// the seeded group has a student: 409 that names the blocker
	w = do("DELETE", "/dean/groups/"+e.m.GroupID, "")
	c := decodeJSON[conflictBody](t, w)
	if w.Code != 409 || c.Error.Code != "conflict" || c.Error.Blockers["students"] != 1 {
		t.Fatalf("delete with students: %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/dean/groups", ""); w.Code != 200 {
		t.Fatalf("list: %d", w.Code)
	}
}

func TestStructureSubjectsAndOfferingBlock(t *testing.T) {
	e, do := newStructEnv(t)
	w := do("POST", "/dean/subjects", `{"code":"CS-101","name":"Algorithms","credits":5}`)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	sub := decodeJSON[idBody](t, w)
	if w := do("POST", "/dean/subjects", `{"code":"CS-101","name":"Other","credits":3}`); w.Code != 409 {
		t.Fatalf("duplicate code: %d", w.Code)
	}
	if w := do("POST", "/dean/subjects", `{"code":"CS-102","name":"X","credits":11}`); w.Code != 422 {
		t.Fatalf("credits out of range: %d", w.Code)
	}
	if w := do("PATCH", "/dean/subjects/"+sub.ID, `{"code":"CS-101","name":"Algorithms II","credits":6}`); w.Code != 200 {
		t.Fatalf("patch: %d", w.Code)
	}
	sem := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"2025 autumn","startDate":"2025-09-01","endDate":"2026-01-31","isCurrent":false}`))
	if _, err := e.app.DB.Exec(t.Context(), `insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1,$2,$3,$4)`,
		sub.ID, e.m.GroupID, e.m.TeacherID, sem.ID); err != nil {
		t.Fatal(err)
	}
	w = do("DELETE", "/dean/subjects/"+sub.ID, "")
	if c := decodeJSON[conflictBody](t, w); w.Code != 409 || c.Error.Blockers["offerings"] != 1 {
		t.Fatalf("delete subject with offerings: %d %s", w.Code, w.Body.String())
	}
	w = do("DELETE", "/dean/semesters/"+sem.ID, "")
	if c := decodeJSON[conflictBody](t, w); w.Code != 409 || c.Error.Blockers["offerings"] != 1 {
		t.Fatalf("delete semester with offerings: %d %s", w.Code, w.Body.String())
	}
	w = do("GET", "/dean/subjects", "")
	list := decodeJSON[struct{ Items []struct{ Offerings int } }](t, w)
	if w.Code != 200 || len(list.Items) != 1 || list.Items[0].Offerings != 1 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
}

func TestStructureSemestersOneCurrent(t *testing.T) {
	e, do := newStructEnv(t)
	a := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"A","startDate":"2025-02-01","endDate":"2025-06-30","isCurrent":true}`))
	b := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"B","startDate":"2025-09-01","endDate":"2026-01-31","isCurrent":true}`))
	currents := func() (n int, id string) {
		_ = e.app.DB.QueryRow(t.Context(), `select count(*), coalesce(max(id::text), '') from semesters where is_current`).Scan(&n, &id)
		return
	}
	if n, id := currents(); n != 1 || id != b.ID {
		t.Fatalf("after creating B current: %d %s", n, id)
	}
	// switching back through PATCH moves the flag
	w := do("PATCH", "/dean/semesters/"+a.ID, `{"name":"A","startDate":"2025-02-01","endDate":"2025-06-30","isCurrent":true}`)
	if w.Code != 200 || !decodeJSON[idBody](t, w).IsCurrent {
		t.Fatalf("switch: %d %s", w.Code, w.Body.String())
	}
	if n, id := currents(); n != 1 || id != a.ID {
		t.Fatalf("after switch: %d %s", n, id)
	}
	// the current semester cannot be un-flagged or deleted
	if w := do("PATCH", "/dean/semesters/"+a.ID, `{"name":"A","startDate":"2025-02-01","endDate":"2025-06-30","isCurrent":false}`); w.Code != 422 {
		t.Fatalf("unset current: %d", w.Code)
	}
	w = do("DELETE", "/dean/semesters/"+a.ID, "")
	if c := decodeJSON[conflictBody](t, w); w.Code != 409 || c.Error.Blockers["current"] != 1 {
		t.Fatalf("delete current: %d %s", w.Code, w.Body.String())
	}
	if w := do("DELETE", "/dean/semesters/"+b.ID, ""); w.Code != 204 {
		t.Fatalf("delete other: %d", w.Code)
	}
	// dates
	if w := do("POST", "/dean/semesters", `{"name":"C","startDate":"2026-02-01","endDate":"2026-02-01"}`); w.Code != 422 {
		t.Fatalf("end not after start: %d", w.Code)
	}
	if w := do("POST", "/dean/semesters", `{"name":"C","startDate":"yesterday","endDate":"2026-02-01"}`); w.Code != 422 {
		t.Fatalf("bad date: %d", w.Code)
	}
}

func TestStructureOfferings(t *testing.T) {
	e, do := newStructEnv(t)
	sub := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"CS-1","name":"Algorithms","credits":5}`))
	sem := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"S","startDate":"2025-09-01","endDate":"2026-01-31","isCurrent":true}`))
	body := func(teacher string) string {
		return `{"subjectId":"` + sub.ID + `","groupId":"` + e.m.GroupID + `","teacherId":"` + teacher + `","semesterId":"` + sem.ID + `"}`
	}
	w := do("POST", "/dean/offerings", body(e.m.TeacherID))
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	off := decodeJSON[idBody](t, w)
	if w := do("POST", "/dean/offerings", body(e.m.TeacherID)); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	// the teacher must have the TEACHER role
	for _, id := range []string{e.m.StudentID, e.m.AdvisorID, "00000000-0000-4000-8000-000000000000"} {
		w := do("POST", "/dean/offerings", body(id))
		if w.Code != 422 || decodeErr(t, w).Error.Fields["teacherId"] == "" {
			t.Fatalf("teacher %s: %d %s", id, w.Code, w.Body.String())
		}
	}
	if w := do("PATCH", "/dean/offerings/"+off.ID, body(e.m.TeacherID)); w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	w = do("GET", "/dean/offerings?semesterId="+sem.ID+"&groupId="+e.m.GroupID, "")
	list := decodeJSON[struct{ Items []struct{ ID string } }](t, w)
	if w.Code != 200 || len(list.Items) != 1 || list.Items[0].ID != off.ID {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/dean/offerings?groupId=nope", ""); w.Code != 422 {
		t.Fatalf("bad filter: %d", w.Code)
	}
	// grades or attendance block the delete
	if _, err := e.app.DB.Exec(t.Context(), `insert into grades (student_id, offering_id, kind, score) values ($1, $2, 'RK1', 80)`, e.m.StudentID, off.ID); err != nil {
		t.Fatal(err)
	}
	w = do("DELETE", "/dean/offerings/"+off.ID, "")
	if c := decodeJSON[conflictBody](t, w); w.Code != 409 || c.Error.Blockers["grades"] != 1 {
		t.Fatalf("delete with grades: %d %s", w.Code, w.Body.String())
	}
	if _, err := e.app.DB.Exec(t.Context(), `delete from grades`); err != nil {
		t.Fatal(err)
	}
	if w := do("DELETE", "/dean/offerings/"+off.ID, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
}
