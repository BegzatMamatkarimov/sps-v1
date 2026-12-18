package handler

import "testing"

// Regression tests for the F-B stage review.

func TestBlankValuesAreRejectedAfterTrim(t *testing.T) {
	_, do := newStructEnv(t)
	for path, body := range map[string]string{
		"/dean/groups":    `{"name":"   ","course":1}`,
		"/dean/subjects":  `{"code":"  ","name":"X","credits":3}`,
		"/dean/semesters": `{"name":" ","startDate":"2025-09-01","endDate":"2026-01-31"}`,
		"/dean/users":     `{"email":"a@demo.kz","fullName":"   ","role":"TEACHER"}`,
	} {
		if w := do("POST", path, body); w.Code != 422 {
			t.Errorf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func TestAdminUsersPagingAndLiteralSearch(t *testing.T) {
	_, do := newStructEnv(t)
	w := do("GET", "/dean/users?page=9&limit=10", "")
	out := decodeJSON[struct {
		Items []adminUserBody
		Total int
	}](t, w)
	if w.Code != 200 || len(out.Items) != 0 || out.Total < 4 {
		t.Fatalf("page past the end must keep the total: %d %s", w.Code, w.Body.String())
	}
	// % and _ are literal characters in the search box, not wildcards
	w = do("GET", "/dean/users?q=%25", "")
	out = decodeJSON[struct {
		Items []adminUserBody
		Total int
	}](t, w)
	if w.Code != 200 || out.Total != 0 {
		t.Fatalf("'%%' matched everything: %d %s", w.Code, w.Body.String())
	}
}

func TestInactiveStaffCannotBeAssigned(t *testing.T) {
	e, do := newStructEnv(t)
	if _, err := e.app.DB.Exec(t.Context(), `update users set is_active = false where id in ($1, $2)`, e.m.AdvisorID, e.m.TeacherID); err != nil {
		t.Fatal(err)
	}
	w := do("POST", "/dean/groups", `{"name":"G-1","course":1,"advisorId":"`+e.m.AdvisorID+`"}`)
	if w.Code != 422 || decodeErr(t, w).Error.Fields["advisorId"] == "" {
		t.Fatalf("inactive advisor: %d %s", w.Code, w.Body.String())
	}
	sub := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"CS-1","name":"A","credits":5}`))
	sem := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"S","startDate":"2025-09-01","endDate":"2026-01-31"}`))
	w = do("POST", "/dean/offerings", `{"subjectId":"`+sub.ID+`","groupId":"`+e.m.GroupID+`","teacherId":"`+e.m.TeacherID+`","semesterId":"`+sem.ID+`"}`)
	if w.Code != 422 || decodeErr(t, w).Error.Fields["teacherId"] == "" {
		t.Fatalf("inactive teacher: %d %s", w.Code, w.Body.String())
	}
}

func TestDeactivatedStudentProfileStaysReadable(t *testing.T) {
	e, do := newStructEnv(t)
	if _, err := e.app.DB.Exec(t.Context(), `update users set is_active = false where id = $1`, e.m.StudentID); err != nil {
		t.Fatal(err)
	}
	// history stays visible to the dean: no 500 and no 404 for a listed student
	if w := do("GET", "/students/"+e.m.StudentID, ""); w.Code != 200 {
		t.Fatalf("profile of a deactivated student: %d %s", w.Code, w.Body.String())
	}
}

func TestOfferingWithDataCannotBeRepointed(t *testing.T) {
	e, do := newStructEnv(t)
	sub := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"CS-1","name":"A","credits":5}`))
	sub2 := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"CS-2","name":"B","credits":5}`))
	sem := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"S","startDate":"2025-09-01","endDate":"2026-01-31","isCurrent":true}`))
	body := func(subject string) string {
		return `{"subjectId":"` + subject + `","groupId":"` + e.m.GroupID + `","teacherId":"` + e.m.TeacherID + `","semesterId":"` + sem.ID + `"}`
	}
	off := decodeJSON[idBody](t, do("POST", "/dean/offerings", body(sub.ID)))
	if _, err := e.app.DB.Exec(t.Context(), `insert into grades (student_id, offering_id, kind, score) values ($1, $2, 'RK1', 80)`, e.m.StudentID, off.ID); err != nil {
		t.Fatal(err)
	}
	w := do("PATCH", "/dean/offerings/"+off.ID, body(sub2.ID))
	if c := decodeJSON[conflictBody](t, w); w.Code != 409 || c.Error.Blockers["grades"] != 1 {
		t.Fatalf("re-point with grades: %d %s", w.Code, w.Body.String())
	}
	if w := do("PATCH", "/dean/offerings/"+off.ID, body(sub.ID)); w.Code != 200 {
		t.Fatalf("same references stay editable: %d %s", w.Code, w.Body.String())
	}
}
