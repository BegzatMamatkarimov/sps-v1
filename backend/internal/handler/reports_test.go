package handler

import (
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"

	"sps/internal/testutil"
	"sps/internal/xlsx"
)

// pdfText extracts the text of a PDF with poppler; the test is skipped where it is not installed.
func pdfText(t *testing.T, b []byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed")
	}
	f := t.TempDir() + "/r.pdf"
	if err := os.WriteFile(f, b, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("pdftotext", "-layout", f, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

type reportsEnv struct {
	router                             http.Handler
	student, teacher, advisor, dean    *http.Cookie
	studentID, groupID, otherStudentID string
	otherAdvisor                       *http.Cookie
	app                                *testutil.App
}

func newReportsEnv(t *testing.T) *reportsEnv {
	t.Helper()
	app, router, student := fullSeed(t)
	e := &reportsEnv{app: app, router: router, student: student,
		teacher: testutil.CookieFor(t, app, "teacher@demo.kz"),
		advisor: testutil.CookieFor(t, app, "advisor@demo.kz"),
		dean:    testutil.CookieFor(t, app, "dean@demo.kz")}
	ctx := t.Context()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(app.DB.QueryRow(ctx, "select u.id, sp.group_id from users u join student_profiles sp on sp.user_id = u.id where u.email = 'student@demo.kz'").Scan(&e.studentID, &e.groupID))
	// a student of another group and that group's advisor
	var otherAdvisorEmail string
	must(app.DB.QueryRow(ctx, `select u.id, a.email from student_profiles sp join users u on u.id = sp.user_id
		join groups g on g.id = sp.group_id join users a on a.id = g.advisor_id
		where sp.group_id <> $1 order by u.email limit 1`, e.groupID).Scan(&e.otherStudentID, &otherAdvisorEmail))
	e.otherAdvisor = testutil.CookieFor(t, app, otherAdvisorEmail)
	return e
}

func (e *reportsEnv) get(t *testing.T, path string, c *http.Cookie) (int, []byte, http.Header) {
	t.Helper()
	w := testutil.DoJSON(t, e.router, "GET", path, "", c)
	return w.Code, w.Body.Bytes(), w.Header()
}

func TestTranscriptOfTheGoldenStudent(t *testing.T) {
	e := newReportsEnv(t)
	// every entitled caller gets the same transcript
	for who, c := range map[string]*http.Cookie{"student": e.student, "advisor": e.advisor, "dean": e.dean} {
		path := "/api/v1/reports/transcript?format=pdf"
		if who != "student" {
			path += "&studentId=" + e.studentID
		}
		code, body, h := e.get(t, path, c)
		if code != 200 || h.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(string(body), "%PDF") {
			t.Fatalf("%s: %d %s", who, code, h.Get("Content-Type"))
		}
		if !strings.Contains(h.Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: not an attachment: %s", who, h.Get("Content-Disposition"))
		}
		txt := pdfText(t, body)
		for _, want := range []string{"Транскрипт", "2.68", "Discrete Mathematics"} {
			if !strings.Contains(txt, want) {
				t.Errorf("%s: the PDF lacks %q:\n%.600s", who, want, txt)
			}
		}
	}
	// Excel: a row per subject, the labels in the user's language
	code, body, h := e.get(t, "/api/v1/reports/transcript?format=xlsx", e.student)
	if code != 200 || !strings.Contains(h.Get("Content-Type"), "spreadsheetml") {
		t.Fatalf("xlsx: %d %s", code, h.Get("Content-Type"))
	}
	tab, err := xlsx.Read(body, []string{"Предмет", "Итог", "Оценка"})
	if err != nil || len(tab.Rows) < 6 {
		t.Fatalf("xlsx rows: %v %d", err, len(tab.Rows))
	}
}

func TestTranscriptAccess(t *testing.T) {
	e := newReportsEnv(t)
	for name, c := range map[string]struct {
		cookie *http.Cookie
		path   string
		want   int
	}{
		"a teacher":                         {e.teacher, "/api/v1/reports/transcript?studentId=" + e.studentID, 403},
		"a student asks for another":        {e.student, "/api/v1/reports/transcript?studentId=" + e.otherStudentID, 404},
		"a student with their own id":       {e.student, "/api/v1/reports/transcript?studentId=" + e.studentID, 200},
		"the advisor of another group":      {e.otherAdvisor, "/api/v1/reports/transcript?studentId=" + e.studentID, 404},
		"the advisor of the own group":      {e.advisor, "/api/v1/reports/transcript?studentId=" + e.studentID, 200},
		"the dean for any student":          {e.dean, "/api/v1/reports/transcript?studentId=" + e.otherStudentID, 200},
		"staff without a student":           {e.dean, "/api/v1/reports/transcript", 422},
		"an unknown student":                {e.dean, "/api/v1/reports/transcript?studentId=00000000-0000-4000-8000-000000000000", 404},
		"a bad format":                      {e.student, "/api/v1/reports/transcript?format=docx", 422},
		"a portfolio of another student":    {e.student, "/api/v1/reports/portfolio?studentId=" + e.otherStudentID, 404},
		"a portfolio for the other advisor": {e.otherAdvisor, "/api/v1/reports/portfolio?studentId=" + e.studentID, 404},
	} {
		if code, _, _ := e.get(t, c.path, c.cookie); code != c.want {
			t.Errorf("%s: %d, want %d", name, code, c.want)
		}
	}
}

func TestPortfolioListsApprovedAchievementsOnly(t *testing.T) {
	e := newReportsEnv(t)
	code, body, _ := e.get(t, "/api/v1/reports/portfolio", e.student)
	if code != 200 {
		t.Fatalf("portfolio: %d", code)
	}
	txt := pdfText(t, body)
	var title string
	_ = e.app.DB.QueryRow(t.Context(), "select title from achievements where student_id = $1 and status = 'APPROVED' limit 1", e.studentID).Scan(&title)
	var pending string
	_ = e.app.DB.QueryRow(t.Context(), "select title from achievements where student_id = $1 and status = 'PENDING' limit 1", e.studentID).Scan(&pending)
	if !strings.Contains(txt, "Портфолио достижений") || !strings.Contains(txt, title) || !strings.Contains(txt, "30") {
		t.Errorf("approved achievement or points missing:\n%.500s", txt)
	}
	if pending != "" && strings.Contains(txt, pending) {
		t.Errorf("a pending achievement %q must not be in the portfolio", pending)
	}
}

func TestReportsUseTheLanguageOfTheUser(t *testing.T) {
	e := newReportsEnv(t)
	if _, err := e.app.DB.Exec(t.Context(), "update users set locale = 'kk' where id = $1", e.studentID); err != nil {
		t.Fatal(err)
	}
	_, body, _ := e.get(t, "/api/v1/reports/portfolio", e.student)
	if txt := pdfText(t, body); !strings.Contains(txt, "Жетістіктер портфолиосы") {
		t.Errorf("not in Kazakh:\n%.300s", txt)
	}
	if _, err := e.app.DB.Exec(t.Context(), "update users set locale = 'en' where id = $1", e.studentID); err != nil {
		t.Fatal(err)
	}
	_, body, _ = e.get(t, "/api/v1/reports/portfolio", e.student)
	if txt := pdfText(t, body); !strings.Contains(txt, "Achievement portfolio") {
		t.Errorf("not in English:\n%.300s", txt)
	}
}

func TestGroupReport(t *testing.T) {
	e := newReportsEnv(t)
	base := "/api/v1/reports/group/" + e.groupID
	for who, c := range map[string]*http.Cookie{"advisor": e.advisor, "dean": e.dean} {
		code, body, h := e.get(t, base+"?format=pdf", c)
		if code != 200 || h.Get("Content-Type") != "application/pdf" {
			t.Fatalf("%s: %d", who, code)
		}
		txt := pdfText(t, body)
		if !strings.Contains(txt, "Отчёт по группе") || !strings.Contains(txt, "2.68") || !strings.Contains(txt, "IS-23-") {
			t.Errorf("%s: content:\n%.600s", who, txt)
		}
	}
	code, body, _ := e.get(t, base+"?format=xlsx", e.dean)
	tab, err := xlsx.Read(body, []string{"Студент", "Накопленный GPA"})
	if code != 200 || err != nil || len(tab.Rows) != 20 {
		t.Fatalf("xlsx: %d %v rows=%d", code, err, len(tab.Rows))
	}
	for name, c := range map[string]struct {
		cookie *http.Cookie
		path   string
		want   int
	}{
		"a student":                    {e.student, base, 403},
		"a teacher":                    {e.teacher, base, 403},
		"the advisor of another group": {e.otherAdvisor, base, 404},
		"an unknown group":             {e.dean, "/api/v1/reports/group/00000000-0000-4000-8000-000000000000", 404},
		"an unknown semester":          {e.dean, base + "?semesterId=00000000-0000-4000-8000-000000000000", 404},
		"a bad format":                 {e.dean, base + "?format=csv", 422},
	} {
		if code, _, _ := e.get(t, c.path, c.cookie); code != c.want {
			t.Errorf("%s: %d, want %d", name, code, c.want)
		}
	}
}
