package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sps/internal/auth"
	"sps/internal/store"
	"sps/internal/testutil"
)

// teacherEnv is a current semester, one subject and an offering of the minimal teacher for the minimal
// group, a second group with its own student and a second teacher with an offering for that group.
type teacherEnv struct {
	t        *testing.T
	router   http.Handler
	app      *testutil.App
	m        testutil.Minimal
	semester string
	offering string
	other    string // the second teacher's offering
	student  string // student of the first group (the minimal student)
	stranger string // student of the second group
	teacher2 string
}

func newTeacherEnv(t *testing.T) *teacherEnv {
	t.Helper()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "offerings", "grades", "attendance")
	e := &teacherEnv{t: t, app: app, m: m, student: m.StudentID}
	e.router = NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Now: func() time.Time { return time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC) }})
	ctx := context.Background()
	scan := func(sql string, args ...any) string {
		var id string
		if err := app.DB.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	hash, _ := auth.HashPassword(testutil.DemoPassword)
	e.semester = scan("insert into semesters (name, start_date, end_date, is_current) values ('2026 Autumn', '2026-09-01', '2026-12-31', true) returning id")
	subject := scan("insert into subjects (code, name, credits) values ('CS101', 'Algorithms', 4) returning id")
	subject2 := scan("insert into subjects (code, name, credits) values ('CS102', 'Databases', 3) returning id")
	e.offering = scan("insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id", subject, m.GroupID, m.TeacherID, e.semester)
	e.teacher2 = scan("insert into users (email, password_hash, full_name, role) values ('teacher2@demo.kz', $1, 'Second Teacher', 'TEACHER') returning id", hash)
	group2 := scan("insert into groups (name, faculty_id, course, advisor_id) values ('IS-23-2', $1, 2, $2) returning id", m.FacultyID, m.AdvisorID)
	e.stranger = scan("insert into users (email, password_hash, full_name, role) values ('stranger@demo.kz', $1, 'Stranger Student', 'STUDENT') returning id", hash)
	if _, err := app.DB.Exec(ctx, "insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, 'S-777', 2023)", e.stranger, group2); err != nil {
		t.Fatal(err)
	}
	e.other = scan("insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id", subject2, group2, e.teacher2, e.semester)
	return e
}

func (e *teacherEnv) do(method, path, body string, role auth.Role) *httptest.ResponseRecorder {
	return testutil.DoJSON(e.t, e.router, method, path, body, testutil.LoginAs(e.t, e.m, role))
}

type offeringBody struct {
	Offering struct {
		ID      string
		Subject struct {
			Code, Name string
			Credits    int
		}
		GroupName    string
		SemesterName string
	}
	Students []struct {
		StudentID      string
		FullName       string
		RK1, RK2, Exam *float64
		Total          *int
		Letter         *string
		AttendanceRate *float64
		Risk           struct{ Level string }
	}
}

func jsonAs[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("body %s: %v", body, err)
	}
	return v
}

func gradeItems(items ...string) string { return `{"items":[` + strings.Join(items, ",") + `]}` }
func cell(student, kind, score string) string {
	return `{"studentId":"` + student + `","kind":"` + kind + `","score":` + score + `}`
}

func TestSaveGradesThenReadBackTotalsAndLetters(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.offering
	w := e.do("PUT", path+"/grades", gradeItems(cell(e.student, "RK1", "80"), cell(e.student, "RK2", "90"), cell(e.student, "EXAM", "100")), auth.RoleTeacher)
	if w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	got := jsonAs[offeringBody](t, w.Body.Bytes())
	if got.Offering.Subject.Code != "CS101" || got.Offering.GroupName != "IS-23-1" || len(got.Students) != 1 {
		t.Fatalf("offering = %+v", got)
	}
	s := got.Students[0]
	// weights 30/30/40 of the reference settings: 24 + 27 + 40 = 91 → A
	if s.Total == nil || *s.Total != 91 || s.Letter == nil || *s.Letter != "A-" || *s.RK1 != 80 || *s.Exam != 100 {
		t.Fatalf("student = %+v", s)
	}
	// the same numbers come back on a plain read, and the student sees them
	again := jsonAs[offeringBody](t, e.do("GET", path, "", auth.RoleTeacher).Body.Bytes())
	if *again.Students[0].Total != 91 {
		t.Fatalf("read back = %+v", again.Students[0])
	}
	var grades struct{ Items []struct{ Total *int } }
	_ = json.Unmarshal(e.do("GET", "/api/v1/student/grades", "", auth.RoleStudent).Body.Bytes(), &grades)
	if len(grades.Items) != 1 || *grades.Items[0].Total != 91 {
		t.Fatalf("the student's grades = %+v", grades.Items)
	}
}

func TestSaveGradesUpdatesAndDeletes(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.offering + "/grades"
	e.do("PUT", path, gradeItems(cell(e.student, "RK1", "60"), cell(e.student, "RK2", "70")), auth.RoleTeacher)
	w := e.do("PUT", path, gradeItems(cell(e.student, "RK1", "65"), cell(e.student, "RK2", "null")), auth.RoleTeacher)
	got := jsonAs[offeringBody](t, w.Body.Bytes()).Students[0]
	if got.RK1 == nil || *got.RK1 != 65 || got.RK2 != nil {
		t.Fatalf("after update and delete = %+v", got)
	}
	var n int
	if err := e.app.DB.QueryRow(context.Background(), "select count(*) from grades where offering_id = $1", e.offering).Scan(&n); err != nil || n != 1 {
		t.Fatalf("grade rows = %d %v", n, err)
	}
	var by string
	if err := e.app.DB.QueryRow(context.Background(), "select updated_by::text from grades where offering_id = $1", e.offering).Scan(&by); err != nil || by != e.m.TeacherID {
		t.Fatalf("updated_by = %q %v", by, err)
	}
}

func TestSaveGradesValidation(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.offering + "/grades"
	for name, tc := range map[string]struct{ body, field, code string }{
		"101":           {gradeItems(cell(e.student, "RK1", "101")), "items[0].score", "out_of_range"},
		"negative":      {gradeItems(cell(e.student, "RK1", "-1")), "items[0].score", "out_of_range"},
		"fraction":      {gradeItems(cell(e.student, "RK1", "70.5")), "items[0].score", "invalid"},
		"unknown kind":  {gradeItems(cell(e.student, "RK3", "50")), "items[0].kind", "invalid"},
		"another group": {gradeItems(cell(e.student, "RK1", "50"), cell(e.stranger, "RK1", "50")), "items[1].studentId", "invalid"},
		"not a uuid":    {gradeItems(cell("abc", "RK1", "50")), "items[0].studentId", "invalid"},
		"empty":         {gradeItems(), "items", "out_of_range"},
	} {
		w := e.do("PUT", path, tc.body, auth.RoleTeacher)
		if w.Code != 422 {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
		var body struct {
			Error struct{ Fields map[string]string }
		}
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body.Error.Fields[tc.field] != tc.code {
			t.Fatalf("%s: fields = %v, want %s=%s", name, body.Error.Fields, tc.field, tc.code)
		}
	}
	// nothing was written by the rejected requests, even the valid first cell of a mixed one
	var n int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from grades").Scan(&n)
	if n != 0 {
		t.Fatalf("%d grades written by rejected requests", n)
	}
}

func TestAnotherTeachersOfferingIsNotFound(t *testing.T) {
	e := newTeacherEnv(t)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/teacher/offerings/" + e.other, ""},
		{"PUT", "/api/v1/teacher/offerings/" + e.other + "/grades", gradeItems(cell(e.stranger, "RK1", "50"))},
		{"GET", "/api/v1/teacher/offerings/not-a-uuid", ""},
	} {
		if w := e.do(c.method, c.path, c.body, auth.RoleTeacher); w.Code != 404 {
			t.Fatalf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
	var n int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from grades").Scan(&n)
	if n != 0 {
		t.Fatal("a foreign offering was written")
	}
}

func TestOfferingsList(t *testing.T) {
	e := newTeacherEnv(t)
	e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/grades", gradeItems(cell(e.student, "RK1", "100"), cell(e.student, "RK2", "100"), cell(e.student, "EXAM", "100")), auth.RoleTeacher)
	w := e.do("GET", "/api/v1/teacher/offerings", "", auth.RoleTeacher)
	var list struct {
		Items []struct {
			ID           string
			Subject      struct{ Name string }
			GroupName    string
			StudentCount int
			AvgTotal     *float64
			AtRiskCount  int
		}
	}
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list.Items) != 1 || list.Items[0].ID != e.offering || list.Items[0].StudentCount != 1 || list.Items[0].AvgTotal == nil || *list.Items[0].AvgTotal != 100 {
		t.Fatalf("list = %s", w.Body)
	}
	if w := e.do("GET", "/api/v1/teacher/offerings?semesterId="+e.semester, "", auth.RoleTeacher); w.Code != 200 {
		t.Fatalf("with semester: %d", w.Code)
	}
	if w := e.do("GET", "/api/v1/teacher/offerings?semesterId="+noSuchID, "", auth.RoleTeacher); w.Code != 404 {
		t.Fatalf("unknown semester: %d", w.Code)
	}
	if w := e.do("GET", "/api/v1/teacher/offerings?semesterId=abc", "", auth.RoleTeacher); w.Code != 422 {
		t.Fatalf("bad semester: %d", w.Code)
	}
	var other struct{ Items []struct{ StudentID string } }
	_ = json.Unmarshal(e.do("GET", "/api/v1/teacher/at-risk", "", auth.RoleTeacher).Body.Bytes(), &other)
	// the teacher sees only the students of their own offering
	for _, it := range other.Items {
		if it.StudentID == e.stranger {
			t.Fatal("a student of another teacher's group is listed")
		}
	}
}

type dayBody struct {
	Date  string
	Items []struct {
		StudentID string
		FullName  string
		Status    *string
	}
}

func attendanceCell(student, status string) string {
	return `{"studentId":"` + student + `","status":"` + status + `"}`
}

func attendanceReq(date string, cells ...string) string {
	return `{"date":"` + date + `","items":[` + strings.Join(cells, ",") + `]}`
}

func TestAttendanceUpsertKeepsOneRowPerStudentAndDate(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.offering + "/attendance"
	if w := e.do("PUT", path, attendanceReq("2026-11-10", attendanceCell(e.student, "ABSENT")), auth.RoleTeacher); w.Code != 200 {
		t.Fatalf("first save: %d %s", w.Code, w.Body)
	}
	w := e.do("PUT", path, attendanceReq("2026-11-10", attendanceCell(e.student, "LATE")), auth.RoleTeacher)
	got := jsonAs[dayBody](t, w.Body.Bytes())
	if got.Date != "2026-11-10" || len(got.Items) != 1 || got.Items[0].Status == nil || *got.Items[0].Status != "LATE" {
		t.Fatalf("after the second save = %s", w.Body)
	}
	var n int
	if err := e.app.DB.QueryRow(context.Background(), "select count(*) from attendance where offering_id = $1", e.offering).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d %v", n, err)
	}
	// another day is another row; reading a day nobody marked has no status
	e.do("PUT", path, attendanceReq("2026-11-11", attendanceCell(e.student, "PRESENT")), auth.RoleTeacher)
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from attendance").Scan(&n)
	if n != 2 {
		t.Fatalf("rows after another day = %d", n)
	}
	empty := jsonAs[dayBody](t, e.do("GET", path+"?date=2026-11-12", "", auth.RoleTeacher).Body.Bytes())
	if len(empty.Items) != 1 || empty.Items[0].Status != nil || empty.Items[0].FullName != "Student Demo" {
		t.Fatalf("unmarked day = %+v", empty)
	}
	// the attendance feeds the student's numbers: 1 late (counted present) + 1 present = 100%
	var att struct{ Rate *float64 }
	_ = json.Unmarshal(e.do("GET", "/api/v1/student/attendance", "", auth.RoleStudent).Body.Bytes(), &att)
	if att.Rate == nil || *att.Rate != 100 {
		t.Fatalf("student attendance rate = %v", att.Rate)
	}
}

func TestAttendanceDefaultsToTodayInsideTheSemester(t *testing.T) {
	e := newTeacherEnv(t)
	got := jsonAs[dayBody](t, e.do("GET", "/api/v1/teacher/offerings/"+e.offering+"/attendance", "", auth.RoleTeacher).Body.Bytes())
	if got.Date != "2026-11-15" {
		t.Fatalf("default date = %s", got.Date)
	}
}

func TestAttendanceValidation(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.offering + "/attendance"
	for name, tc := range map[string]struct{ body, field, code string }{
		"far future":      {attendanceReq("2026-11-20", attendanceCell(e.student, "PRESENT")), "date", "out_of_range"},
		"before semester": {attendanceReq("2026-08-31", attendanceCell(e.student, "PRESENT")), "date", "out_of_range"},
		"not a date":      {attendanceReq("15.11.2026", attendanceCell(e.student, "PRESENT")), "date", "invalid"},
		"unknown status":  {attendanceReq("2026-11-10", attendanceCell(e.student, "SICK")), "items[0].status", "invalid"},
		"another group":   {attendanceReq("2026-11-10", attendanceCell(e.stranger, "PRESENT")), "items[0].studentId", "invalid"},
		"no items":        {attendanceReq("2026-11-10"), "items", "out_of_range"},
	} {
		w := e.do("PUT", path, tc.body, auth.RoleTeacher)
		var body struct {
			Error struct{ Fields map[string]string }
		}
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if w.Code != 422 || body.Error.Fields[tc.field] != tc.code {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	// one day of tolerance for time zones east of UTC: tomorrow's date is accepted
	if w := e.do("PUT", path, attendanceReq("2026-11-16", attendanceCell(e.student, "PRESENT")), auth.RoleTeacher); w.Code != 200 {
		t.Fatalf("tomorrow: %d %s", w.Code, w.Body)
	}
	if w := e.do("GET", path+"?date=abc", "", auth.RoleTeacher); w.Code != 422 {
		t.Fatalf("bad date in the query: %d", w.Code)
	}
	var n int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from attendance where date <> '2026-11-16'").Scan(&n)
	if n != 0 {
		t.Fatalf("%d rows from rejected requests", n)
	}
}

func TestAttendanceOfAnotherTeachersOffering(t *testing.T) {
	e := newTeacherEnv(t)
	path := "/api/v1/teacher/offerings/" + e.other + "/attendance"
	if w := e.do("GET", path, "", auth.RoleTeacher); w.Code != 404 {
		t.Fatalf("read: %d", w.Code)
	}
	if w := e.do("PUT", path, attendanceReq("2026-11-10", attendanceCell(e.stranger, "PRESENT")), auth.RoleTeacher); w.Code != 404 {
		t.Fatalf("write: %d", w.Code)
	}
}

func TestAWriteNeverLandsInAnotherTeachersOffering(t *testing.T) {
	e := newTeacherEnv(t)
	// the service refuses it with 404 (above); the SQL itself is scoped by the teacher too: write straight
	// through the store as the first teacher into the second teacher's offering
	q := newTeacherQueries(e)
	if err := q.UpsertGrade(context.Background(), teacherWrite(e, e.other, e.stranger, e.m.TeacherID)); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from grades").Scan(&n)
	if n != 0 {
		t.Fatalf("the query wrote %d rows into a foreign offering", n)
	}
	if err := q.UpsertGrade(context.Background(), teacherWrite(e, e.other, e.stranger, e.teacher2)); err != nil {
		t.Fatal(err)
	}
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from grades").Scan(&n)
	if n != 1 {
		t.Fatalf("the owner's write is missing: %d rows", n)
	}
}

func TestDuplicateCellsInOneRequestAreRejected(t *testing.T) {
	e := newTeacherEnv(t)
	w := e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/grades", gradeItems(cell(e.student, "RK1", "50"), cell(e.student, "RK1", "60")), auth.RoleTeacher)
	if w.Code != 422 {
		t.Fatalf("grades: %d %s", w.Code, w.Body)
	}
	w = e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/attendance", attendanceReq("2026-11-10", attendanceCell(e.student, "LATE"), attendanceCell(e.student, "ABSENT")), auth.RoleTeacher)
	if w.Code != 422 {
		t.Fatalf("attendance: %d %s", w.Code, w.Body)
	}
}

func newTeacherQueries(e *teacherEnv) *store.Queries { return store.New(e.app.DB) }

func teacherWrite(e *teacherEnv, offering, student, teacher string) store.UpsertGradeParams {
	return store.UpsertGradeParams{StudentID: student, OfferingID: offering, TeacherID: teacher, Kind: store.GradeKindRK1, Score: 50}
}
