package handler

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sps/internal/service"
	"sps/internal/xlsx"
)

type importEnv struct {
	*structEnv
	post                  func(kind string, dry bool, file []byte) *httptest.ResponseRecorder
	semesterID, subjectID string
}

// newImportEnv is the minimal fixture plus a semester "2026 Autumn", a subject ALG and its offering for IS-23-1
// (student S-001 is student@demo.kz).
func newImportEnv(t *testing.T) *importEnv {
	t.Helper()
	e, do := newStructEnv(t)
	sem := decodeJSON[idBody](t, do("POST", "/dean/semesters", `{"name":"2026 Autumn","startDate":"2026-09-07","endDate":"2026-12-20","isCurrent":true}`))
	sub := decodeJSON[idBody](t, do("POST", "/dean/subjects", `{"code":"ALG","name":"Algorithms","credits":5}`))
	body := `{"subjectId":"` + sub.ID + `","groupId":"` + e.m.GroupID + `","teacherId":"` + e.m.TeacherID + `","semesterId":"` + sem.ID + `"}`
	if w := do("POST", "/dean/offerings", body); w.Code != 201 {
		t.Fatalf("offering: %d %s", w.Code, w.Body.String())
	}
	cookie := e.login(t, "dean@demo.kz", "demo1234")
	post := func(kind string, dry bool, file []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		if file != nil {
			part, _ := mw.CreateFormFile("file", "import.xlsx")
			_, _ = part.Write(file)
		}
		_ = mw.Close()
		q := "?dryRun=false"
		if dry {
			q = "?dryRun=true"
		}
		req := httptest.NewRequest("POST", "/api/v1/dean/import/"+kind+q, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		return w
	}
	return &importEnv{structEnv: e, post: post, semesterID: sem.ID, subjectID: sub.ID}
}

func sheet(t *testing.T, headers []string, rows ...[]any) []byte {
	t.Helper()
	b, err := xlsx.Write("data", headers, rows)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var studentHeaders = []string{"email", "full_name", "group", "student_number"}

func count(t *testing.T, e *importEnv, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.app.DB.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestImportTemplatesAreWorkbooksWithTheHeaders(t *testing.T) {
	e, do := newStructEnv(t)
	_ = e
	for kind, first := range map[string]string{"students": "email", "grades": "student_number", "attendance": "student_number"} {
		w := do("GET", "/dean/import/"+kind+"/template", "")
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "spreadsheetml") {
			t.Fatalf("%s: %d %s", kind, w.Code, w.Header().Get("Content-Type"))
		}
		tab, err := xlsx.Read(w.Body.Bytes(), []string{first})
		if err != nil || len(tab.Rows) != 1 {
			t.Errorf("%s template does not read back: %v %+v", kind, err, tab)
		}
	}
}

func TestImportStudentsDryRunReportsEveryRowAndWritesNothing(t *testing.T) {
	e := newImportEnv(t)
	users := count(t, e, "select count(*) from users")
	file := sheet(t, studentHeaders,
		[]any{"ok@x.kz", "Aigerim", "IS-23-1", "N-1"},
		[]any{"", "No Email", "IS-23-1", "N-2"},
		[]any{"bad email", "Bad", "IS-99-9", "N-3"},
		[]any{"ok@x.kz", "Twin", "IS-23-1", "N-4"},            // the same email twice in the file
		[]any{"teacher@demo.kz", "Teacher", "IS-23-1", "N-5"}, // a teacher's email
		[]any{"new@x.kz", "Number Taken", "IS-23-1", "S-001"}, // the number of student@demo.kz
		[]any{"gr@x.kz", "Group Missing", "", "N-7"},
	)
	w := e.post("students", true, file)
	if w.Code != 200 {
		t.Fatalf("dry run: %d %s", w.Code, w.Body.String())
	}
	res := decodeJSON[service.ImportResult](t, w)
	got := map[string]bool{}
	for _, er := range res.Errors {
		got[strings.Join([]string{itoa(er.Row), er.Column, er.Code}, "/")] = true
	}
	for _, want := range []string{"3/email/required", "4/email/invalid", "4/group/unknown", "5/email/duplicate", "6/email/conflict", "7/student_number/conflict", "8/group/required"} {
		if !got[want] {
			t.Errorf("missing error %s in %v", want, res.Errors)
		}
	}
	if res.Rows != 7 || res.Created != 1 || !res.DryRun || len(res.Credentials) != 0 {
		t.Errorf("result: %+v", res)
	}
	if count(t, e, "select count(*) from users") != users {
		t.Error("a dry run wrote users")
	}
}

func TestImportStudentsCommitCreatesUpdatesAndIsIdempotent(t *testing.T) {
	e := newImportEnv(t)
	file := sheet(t, studentHeaders,
		[]any{"New.One@x.kz", " Aigerim Sadykova ", "is-23-1", "N-1"}, // case and spaces do not matter
		[]any{"student@demo.kz", "Renamed Student", "IS-23-1", "S-001"},
		[]any{"two@x.kz", "Bek", "IS-23-1", "N-2"},
	)
	w := e.post("students", false, file)
	if w.Code != 200 {
		t.Fatalf("commit: %d %s", w.Code, w.Body.String())
	}
	res := decodeJSON[service.ImportResult](t, w)
	if res.Created != 2 || res.Updated != 1 || len(res.Credentials) != 2 || res.DryRun {
		t.Fatalf("result: %+v", res)
	}
	for _, c := range res.Credentials {
		if len(c.Password) < 12 {
			t.Errorf("password for %s is too short", c.Email)
		}
		e.login(t, c.Email, c.Password) // the one-time password works
	}
	var name string
	_ = e.app.DB.QueryRow(t.Context(), "select full_name from users where email = 'student@demo.kz'").Scan(&name)
	if name != "Renamed Student" {
		t.Errorf("update lost: %q", name)
	}
	if res.Credentials[0].Email != "new.one@x.kz" {
		t.Errorf("emails are stored lower case: %s", res.Credentials[0].Email)
	}

	// the same file again changes nothing and hands out no passwords
	again := decodeJSON[service.ImportResult](t, e.post("students", false, file))
	if again.Created != 0 || again.Updated != 0 || again.Unchanged != 3 || len(again.Credentials) != 0 {
		t.Errorf("re-import: %+v", again)
	}
}

func TestImportCommitWithErrorsIsRejectedAndWritesNothing(t *testing.T) {
	e := newImportEnv(t)
	users := count(t, e, "select count(*) from users")
	file := sheet(t, studentHeaders,
		[]any{"good@x.kz", "Good", "IS-23-1", "N-1"},
		[]any{"bad@x.kz", "Bad", "NOPE", "N-2"},
	)
	w := e.post("students", false, file)
	if w.Code != 422 {
		t.Fatalf("commit with errors: %d %s", w.Code, w.Body.String())
	}
	res := decodeJSON[service.ImportResult](t, w)
	if len(res.Errors) != 1 || res.Errors[0].Row != 3 || res.Errors[0].Column != "group" {
		t.Errorf("errors: %+v", res.Errors)
	}
	if count(t, e, "select count(*) from users") != users {
		t.Error("a rejected commit wrote users")
	}
}

func TestImportFileProblems(t *testing.T) {
	e := newImportEnv(t)
	cases := map[string]struct {
		file []byte
		code int
		want string
	}{
		"not a workbook": {[]byte("hello"), 422, "invalid"},
		"no file":        {nil, 422, "required"},
		"over 2 MB":      {bytes.Repeat([]byte{'x'}, xlsx.MaxBytes+10), 422, "too_long"},
	}
	for name, c := range cases {
		w := e.post("students", true, c.file)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	// a file without the required columns: every missing column is a row-1 error
	w := e.post("students", true, sheet(t, []string{"email", "full_name"}, []any{"a@x.kz", "A"}))
	res := decodeJSON[service.ImportResult](t, w)
	if w.Code != 200 || len(res.Errors) != 2 || res.Errors[0].Code != "missing_column" || res.Errors[0].Row != 1 {
		t.Errorf("missing columns: %d %+v", w.Code, res.Errors)
	}
	if w := e.post("teachers", true, sheet(t, studentHeaders)); w.Code != 404 { // not a route at all
		t.Errorf("unknown kind: %d", w.Code)
	}
}

var gradeHeaders = []string{"student_number", "subject_code", "semester", "kind", "score"}

func TestImportGradesIsAllOrNothingAndIdempotent(t *testing.T) {
	e := newImportEnv(t)
	good := sheet(t, gradeHeaders,
		[]any{"S-001", "alg", "2026 autumn", "rk1", "85,5"}, // a comma decimal, any case
		[]any{"S-001", "ALG", "2026 Autumn", "RK2", 70},
		[]any{"S-001", "ALG", "2026 Autumn", "EXAM", 90.126},
	)
	w := e.post("grades", false, good)
	res := decodeJSON[service.ImportResult](t, w)
	if w.Code != 200 || res.Created != 3 {
		t.Fatalf("commit: %d %+v", w.Code, res)
	}
	var score float64
	_ = e.app.DB.QueryRow(t.Context(), "select score::float8 from grades where kind = 'RK1'").Scan(&score)
	if score != 85.5 {
		t.Errorf("rk1 = %v", score)
	}
	_ = e.app.DB.QueryRow(t.Context(), "select score::float8 from grades where kind = 'EXAM'").Scan(&score)
	if score != 90.13 {
		t.Errorf("two decimals: exam = %v", score)
	}

	// re-import: nothing changes, not even updated_at
	var before time.Time
	_ = e.app.DB.QueryRow(t.Context(), "select max(updated_at) from grades").Scan(&before)
	again := decodeJSON[service.ImportResult](t, e.post("grades", false, good))
	var after time.Time
	_ = e.app.DB.QueryRow(t.Context(), "select max(updated_at) from grades").Scan(&after)
	if again.Created != 0 || again.Updated != 0 || again.Unchanged != 3 || !before.Equal(after) {
		t.Errorf("re-import: %+v before=%v after=%v", again, before, after)
	}

	// a changed score is an update; one bad row anywhere rolls the whole commit back
	mixed := sheet(t, gradeHeaders,
		[]any{"S-001", "ALG", "2026 Autumn", "RK1", 60},
		[]any{"S-001", "ALG", "2026 Autumn", "RK2", 101},
	)
	if w := e.post("grades", false, mixed); w.Code != 422 || !strings.Contains(w.Body.String(), "out_of_range") {
		t.Fatalf("mixed commit: %d %s", w.Code, w.Body.String())
	}
	_ = e.app.DB.QueryRow(t.Context(), "select score::float8 from grades where kind = 'RK1'").Scan(&score)
	if score != 85.5 {
		t.Errorf("a rejected commit changed rk1 to %v", score)
	}
	fixed := sheet(t, gradeHeaders, []any{"S-001", "ALG", "2026 Autumn", "RK1", 60})
	up := decodeJSON[service.ImportResult](t, e.post("grades", false, fixed))
	if up.Updated != 1 {
		t.Errorf("update: %+v", up)
	}
}

func TestImportGradesRowErrors(t *testing.T) {
	e := newImportEnv(t)
	file := sheet(t, gradeHeaders,
		[]any{"", "ALG", "2026 Autumn", "RK1", 80},
		[]any{"S-999", "ALG", "2026 Autumn", "RK1", 80},
		[]any{"S-001", "XXX", "2026 Autumn", "RK1", 80},
		[]any{"S-001", "ALG", "2027 Spring", "RK1", 80},
		[]any{"S-001", "ALG", "2026 Autumn", "MID", 80},
		[]any{"S-001", "ALG", "2026 Autumn", "RK1", "abc"},
		[]any{"S-001", "ALG", "2026 Autumn", "RK1", 80},
		[]any{"S-001", "ALG", "2026 Autumn", "RK1", 81}, // the same grade twice
	)
	res := decodeJSON[service.ImportResult](t, e.post("grades", true, file))
	got := map[string]bool{}
	for _, er := range res.Errors {
		got[itoa(er.Row)+"/"+er.Column+"/"+er.Code] = true
	}
	for _, want := range []string{"2/student_number/required", "3/student_number/unknown", "4/subject_code/unknown", "5/semester/unknown", "6/kind/invalid", "7/score/invalid", "9/kind/duplicate"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, res.Errors)
		}
	}
	// a subject that exists but is not taught to the student's group that semester
	e.app.Truncate(t, "offerings")
	r2 := decodeJSON[service.ImportResult](t, e.post("grades", true, sheet(t, gradeHeaders, []any{"S-001", "ALG", "2026 Autumn", "RK1", 80})))
	if len(r2.Errors) != 1 || r2.Errors[0].Code != "no_offering" {
		t.Errorf("no offering: %+v", r2.Errors)
	}
}

func TestImportAttendance(t *testing.T) {
	e := newImportEnv(t)
	headers := []string{"student_number", "subject_code", "semester", "date", "status"}
	file := sheet(t, headers,
		[]any{"S-001", "ALG", "2026 Autumn", "2026-09-07", "present"},
		[]any{"S-001", "ALG", "2026 Autumn", "08.09.2026", "LATE"}, // the dotted spelling
		[]any{"S-001", "ALG", "2026 Autumn", "46274", "ABSENT"},    // an Excel serial number (2026-09-09)
	)
	res := decodeJSON[service.ImportResult](t, e.post("attendance", false, file))
	if res.Created != 3 || len(res.Errors) != 0 {
		t.Fatalf("commit: %+v", res)
	}
	if n := count(t, e, "select count(*) from attendance where date = '2026-09-09' and status = 'ABSENT'"); n != 1 {
		t.Errorf("the serial number date was not read: %d", n)
	}
	again := decodeJSON[service.ImportResult](t, e.post("attendance", false, file))
	if again.Created != 0 || again.Updated != 0 || again.Unchanged != 3 {
		t.Errorf("re-import: %+v", again)
	}
	changed := sheet(t, headers, []any{"S-001", "ALG", "2026 Autumn", "2026-09-07", "EXCUSED"})
	if up := decodeJSON[service.ImportResult](t, e.post("attendance", false, changed)); up.Updated != 1 {
		t.Errorf("update: %+v", up)
	}
	bad := sheet(t, headers,
		[]any{"S-001", "ALG", "2026 Autumn", "never", "PRESENT"},
		[]any{"S-001", "ALG", "2026 Autumn", "2026-09-10", "SICK"},
	)
	r := decodeJSON[service.ImportResult](t, e.post("attendance", true, bad))
	if len(r.Errors) != 2 || r.Errors[0].Column != "date" || r.Errors[1].Column != "status" {
		t.Errorf("errors: %+v", r.Errors)
	}
}

func TestImportDryRunFlagIsStrict(t *testing.T) {
	e := newImportEnv(t)
	file := sheet(t, studentHeaders, []any{"flag@x.kz", "Flag", "IS-23-1", "F-1"})
	for _, v := range []string{"yes", "tru", "2"} {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		part, _ := mw.CreateFormFile("file", "import.xlsx")
		_, _ = part.Write(file)
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/api/v1/dean/import/students?dryRun="+v, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.AddCookie(e.login(t, "dean@demo.kz", "demo1234"))
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		if w.Code != 422 || !strings.Contains(w.Body.String(), "dryRun") {
			t.Errorf("dryRun=%s: %d %s", v, w.Code, w.Body.String())
		}
	}
	if n := count(t, e, "select count(*) from users where email = 'flag@x.kz'"); n != 0 {
		t.Errorf("a malformed flag wrote %d accounts", n)
	}
}

func TestImportRenameLeavesActivityAlone(t *testing.T) {
	e := newImportEnv(t)
	if _, err := e.app.DB.Exec(t.Context(), "update users set is_active = false where email = 'student@demo.kz'"); err != nil {
		t.Fatal(err)
	}
	w := e.post("students", false, sheet(t, studentHeaders, []any{"student@demo.kz", "Renamed", "IS-23-1", "S-001"}))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if n := count(t, e, "select count(*) from users where email = 'student@demo.kz' and is_active = false and full_name = 'Renamed'"); n != 1 {
		t.Error("the import must rename the student and keep the account deactivated")
	}
}

func TestImportRefusesTooManyNewAccountsAndReturnsEmptyErrorLists(t *testing.T) {
	e := newImportEnv(t)
	rows := make([][]any, service.MaxNewAccounts+1)
	for i := range rows {
		rows[i] = []any{"bulk" + itoa(i) + "@x.kz", "Bulk", "IS-23-1", "B-" + itoa(i)}
	}
	res := decodeJSON[service.ImportResult](t, e.post("students", true, sheet(t, studentHeaders, rows...)))
	found := false
	for _, er := range res.Errors {
		found = found || er.Code == "too_many_new_accounts"
	}
	if !found {
		t.Errorf("1001 new accounts must be refused: %+v", res.Errors)
	}
	if w := e.post("students", false, sheet(t, studentHeaders, rows...)); w.Code != 422 {
		t.Errorf("a commit of 1001 new accounts: %d", w.Code)
	}
	// the error list is an empty array, never null, so the client can always read .length
	w := e.post("students", true, sheet(t, studentHeaders, []any{"ok@x.kz", "Ok", "IS-23-1", "OK-1"}))
	if !strings.Contains(w.Body.String(), `"errors":[]`) {
		t.Errorf("errors must be []: %s", w.Body.String())
	}
}
