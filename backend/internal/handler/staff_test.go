package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"sps/internal/testutil"
)

type staffEnv struct {
	t      *testing.T
	router http.Handler
	app    *testutil.App
}

func newStaffEnv(t *testing.T) *staffEnv {
	t.Helper()
	app, router, _ := fullSeed(t)
	return &staffEnv{t: t, router: router, app: app}
}

func (e *staffEnv) get(path, email string) (int, []byte) {
	w := testutil.DoJSON(e.t, e.router, "GET", path, "", testutil.CookieFor(e.t, e.app, email))
	return w.Code, w.Body.Bytes()
}

func (e *staffEnv) id(sql string, args ...any) string {
	e.t.Helper()
	var id string
	if err := e.app.DB.QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

type advisorStudents struct {
	Items []struct {
		StudentID, FullName, StudentNumber string
		GPA, AttendanceRate                *float64
		Risk                               struct {
			Level   string
			Reasons []string
		}
		Points int
	}
	Total int
}

func TestAdvisorOverviewOnTheDemoGroup(t *testing.T) {
	e := newStaffEnv(t)
	code, body := e.get("/api/v1/advisor/overview", "advisor@demo.kz")
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	var o struct {
		Group struct {
			Name   string
			Course int
		}
		StudentCount   int
		AvgGPA         *float64 `json:"avgGpa"`
		AttendanceRate *float64
		Risk           struct{ Low, Medium, High int }
		PendingReviews int
	}
	_ = json.Unmarshal(body, &o)
	if o.Group.Name != "IS-23-1" || o.StudentCount != 20 || o.Risk.Low+o.Risk.Medium+o.Risk.High != 20 {
		t.Fatalf("overview = %s", body)
	}
	if o.AvgGPA == nil || *o.AvgGPA < 2 || *o.AvgGPA > 4 || o.AttendanceRate == nil {
		t.Fatalf("averages = %s", body)
	}
	if o.Risk.Medium+o.Risk.High == 0 {
		t.Fatalf("the demo group has students at risk: %s", body)
	}
	// the number of pending achievements of the group is what the inbox of the advisor shows
	var inbox struct{ Total int }
	w := testutil.DoJSON(t, e.router, "GET", "/api/v1/advisor/reviews?status=PENDING", "", testutil.CookieFor(t, e.app, "advisor@demo.kz"))
	_ = json.Unmarshal(w.Body.Bytes(), &inbox)
	if o.PendingReviews != inbox.Total || o.PendingReviews == 0 {
		t.Fatalf("pending %d vs inbox %d", o.PendingReviews, inbox.Total)
	}
}

func TestAdvisorStudentsFiltersAndGoldenRow(t *testing.T) {
	e := newStaffEnv(t)
	_, body := e.get("/api/v1/advisor/students", "advisor@demo.kz")
	var all advisorStudents
	_ = json.Unmarshal(body, &all)
	if len(all.Items) != 20 || all.Total != 20 {
		t.Fatalf("students = %d (total %d)", len(all.Items), all.Total)
	}
	var golden *struct{ ok bool }
	for _, s := range all.Items {
		if s.FullName == "" || s.StudentNumber == "" {
			t.Fatalf("row without name or number: %+v", s)
		}
		if s.StudentID == e.id("select id from users where email = 'student@demo.kz'") {
			golden = &struct{ ok bool }{true}
			if s.GPA == nil || *s.GPA != 2.68 || s.Risk.Level != "MEDIUM" || s.Points != 30 {
				t.Fatalf("golden row = %+v", s)
			}
		}
	}
	if golden == nil {
		t.Fatal("the golden student is not in the list")
	}
	_, body = e.get("/api/v1/advisor/students?risk=MEDIUM", "advisor@demo.kz")
	var medium advisorStudents
	_ = json.Unmarshal(body, &medium)
	if len(medium.Items) == 0 || len(medium.Items) >= 20 {
		t.Fatalf("medium = %d", len(medium.Items))
	}
	for _, s := range medium.Items {
		if s.Risk.Level != "MEDIUM" {
			t.Fatalf("risk filter leaked %s", s.Risk.Level)
		}
	}
	_, body = e.get("/api/v1/advisor/students?q=%D0%B0%D0%B9%D0%B3%D0%B5%D1%80%D0%B8%D0%BC", "advisor@demo.kz") // "айгерим", any case
	var found advisorStudents
	_ = json.Unmarshal(body, &found)
	if len(found.Items) != 1 || !strings.HasPrefix(found.Items[0].FullName, "Айгерим") {
		t.Fatalf("search = %+v", found.Items)
	}
	_, body = e.get("/api/v1/advisor/students?q="+found.Items[0].StudentNumber, "advisor@demo.kz")
	_ = json.Unmarshal(body, &found)
	if len(found.Items) != 1 {
		t.Fatalf("search by number = %d", len(found.Items))
	}
	if code, _ := e.get("/api/v1/advisor/students?risk=EXTREME", "advisor@demo.kz"); code != 422 {
		t.Fatalf("bad risk: %d", code)
	}
}

func TestStudentPageForAdvisorAndDean(t *testing.T) {
	e := newStaffEnv(t)
	golden := e.id("select id from users where email = 'student@demo.kz'")
	for _, who := range []string{"advisor@demo.kz", "dean@demo.kz"} {
		code, body := e.get("/api/v1/students/"+golden, who)
		if code != 200 {
			t.Fatalf("%s: %d %s", who, code, body)
		}
		var p struct {
			User    struct{ Email, FullName, StudentNumber string }
			Summary struct {
				GPA     *float64 `json:"gpa"`
				Credits int      `json:"creditsEarned"`
				Risk    struct{ Level string }
				Rank    struct{ GPA struct{ Place, Of int } }
			}
			Grades       []struct{ Subject struct{ Name string } }
			GPATrend     struct{ Items []struct{ GPA float64 } } `json:"gpaTrend"`
			Attendance   struct{ Rate *float64 }
			Achievements []struct{ Status string }
		}
		_ = json.Unmarshal(body, &p)
		if p.User.Email != "student@demo.kz" || p.User.StudentNumber == "" {
			t.Fatalf("%s: user = %+v", who, p.User)
		}
		if p.Summary.GPA == nil || *p.Summary.GPA != 2.68 || p.Summary.Credits != 12 || p.Summary.Risk.Level != "MEDIUM" || p.Summary.Rank.GPA.Of != 20 {
			t.Fatalf("%s: summary = %s", who, body)
		}
		if len(p.Grades) == 0 || len(p.GPATrend.Items) == 0 || p.Attendance.Rate == nil || len(p.Achievements) != 2 {
			t.Fatalf("%s: grades %d, trend %d, achievements %d", who, len(p.Grades), len(p.GPATrend.Items), len(p.Achievements))
		}
	}
}

func TestStudentPageAccessRules(t *testing.T) {
	e := newStaffEnv(t)
	// a student of a group the demo advisor does not look after
	stranger := e.id(`select sp.user_id from student_profiles sp join groups g on g.id = sp.group_id
		join users adv on adv.email = 'advisor@demo.kz' where g.advisor_id is distinct from adv.id order by sp.user_id limit 1`)
	if code, _ := e.get("/api/v1/students/"+stranger, "advisor@demo.kz"); code != 404 {
		t.Fatalf("another group's student for the advisor: %d", code)
	}
	if code, _ := e.get("/api/v1/students/"+stranger, "dean@demo.kz"); code != 200 {
		t.Fatalf("the dean sees every student: %d", code)
	}
	for _, c := range []struct {
		email string
		want  int
	}{{"teacher@demo.kz", 403}, {"student@demo.kz", 403}} {
		if code, _ := e.get("/api/v1/students/"+stranger, c.email); code != c.want {
			t.Fatalf("%s: %d", c.email, code)
		}
	}
	// ids that are not students: a teacher's id, garbage
	teacher := e.id("select id from users where email = 'teacher@demo.kz'")
	for _, id := range []string{teacher, "not-a-uuid", noSuchID} {
		if code, _ := e.get("/api/v1/students/"+id, "dean@demo.kz"); code != 404 {
			t.Fatalf("%s: %d", id, code)
		}
	}
	// the advisor area is for the advisor only
	for _, email := range []string{"teacher@demo.kz", "student@demo.kz", "dean@demo.kz"} {
		if code, _ := e.get("/api/v1/advisor/overview", email); code != 403 {
			t.Fatalf("%s: overview %d", email, code)
		}
	}
}

func TestAdvisorRatingRanksOnlyTheOwnGroup(t *testing.T) {
	e := newStaffEnv(t)
	var gpa, plus struct {
		Items []struct {
			Rank      int
			StudentID string
			FullName  string
			GroupName string
			GPA       float64
			Points    int
			Score     float64
			IsMe      bool
		}
	}
	_, body := e.get("/api/v1/advisor/rating", "advisor@demo.kz")
	_ = json.Unmarshal(body, &gpa)
	_, body = e.get("/api/v1/advisor/rating?mode=gpa_plus", "advisor@demo.kz")
	_ = json.Unmarshal(body, &plus)
	if len(gpa.Items) != 20 || len(plus.Items) != 20 {
		t.Fatalf("rows: %d / %d", len(gpa.Items), len(plus.Items))
	}
	for i, r := range plus.Items {
		if r.GroupName != "IS-23-1" || r.IsMe || r.FullName == "" {
			t.Fatalf("row %d = %+v", i, r)
		}
		if i > 0 && r.Score > plus.Items[i-1].Score {
			t.Fatalf("not sorted by score at %d", i)
		}
		if r.Score < r.GPA {
			t.Fatalf("the bonus cannot be negative: %+v", r)
		}
	}
	if gpa.Items[0].Rank != 1 || gpa.Items[0].Score != gpa.Items[0].GPA {
		t.Fatalf("gpa mode: %+v", gpa.Items[0])
	}
	// the same ranking as the student sees in their group, row by row
	var student struct {
		Items []struct {
			Rank      int
			StudentID string
			Score     float64
		}
	}
	w := testutil.DoJSON(t, e.router, "GET", "/api/v1/student/rating?mode=gpa_plus", "", testutil.CookieFor(t, e.app, "student@demo.kz"))
	_ = json.Unmarshal(w.Body.Bytes(), &student)
	for i, r := range student.Items {
		if plus.Items[i].StudentID != r.StudentID || plus.Items[i].Rank != r.Rank || plus.Items[i].Score != r.Score {
			t.Fatalf("row %d differs from the student's view: %+v vs %+v", i, plus.Items[i], r)
		}
	}
	if code, _ := e.get("/api/v1/advisor/rating?mode=best", "advisor@demo.kz"); code != 422 {
		t.Fatalf("bad mode: %d", code)
	}
	for _, email := range []string{"student@demo.kz", "teacher@demo.kz", "dean@demo.kz"} {
		if code, _ := e.get("/api/v1/advisor/rating", email); code != 403 {
			t.Fatalf("%s: %d", email, code)
		}
	}
}
