package handler

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"sps/internal/seed"
	"sps/internal/testutil"
)

// fullSeed fills the database with the demo dataset and returns a router and the golden student's cookie.
func fullSeed(t *testing.T) (*testutil.App, http.Handler, *http.Cookie) {
	t.Helper()
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})
	return app, router, testutil.CookieFor(t, app, "student@demo.kz")
}

func getJSON(t *testing.T, router http.Handler, path string, c *http.Cookie, dst any) *httptest.ResponseRecorder {
	t.Helper()
	w := testutil.DoJSON(t, router, "GET", path, "", c)
	if dst != nil && w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
			t.Fatalf("body %s: %v", w.Body.String(), err)
		}
	}
	return w
}

type summaryBody struct {
	GPA            *float64 `json:"gpa"`
	SemesterGPA    *float64 `json:"semesterGpa"`
	CreditsEarned  int      `json:"creditsEarned"`
	AttendanceRate *float64 `json:"attendanceRate"`
	Rank           struct {
		GPA     struct{ Place, Of int } `json:"gpa"`
		GPAPlus struct{ Place, Of int } `json:"gpaPlus"`
	} `json:"rank"`
	Risk struct {
		Level   string   `json:"level"`
		Score   int      `json:"score"`
		Reasons []string `json:"reasons"`
		Method  string   `json:"method"`
	} `json:"risk"`
	Achievements struct{ Approved, Pending, Points int } `json:"achievements"`
}

func TestSummaryGoldenStudent(t *testing.T) {
	_, router, c := fullSeed(t)
	var s summaryBody
	if w := getJSON(t, router, "/api/v1/student/summary", c, &s); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if s.GPA == nil || *s.GPA != 2.68 {
		t.Errorf("gpa %v, want 2.68", s.GPA)
	}
	if s.SemesterGPA != nil {
		t.Errorf("the current semester has no completed offerings: %v", *s.SemesterGPA)
	}
	if s.CreditsEarned != 12 {
		t.Errorf("credits earned %d, want 12", s.CreditsEarned)
	}
	if s.AttendanceRate == nil || math.Round(*s.AttendanceRate) != 79 {
		t.Errorf("attendance rate %v, want 79%%", s.AttendanceRate)
	}
	if s.Risk.Method != "RULES" {
		t.Errorf("risk method %q, want RULES by default", s.Risk.Method)
	}
	if s.Risk.Level != "MEDIUM" || s.Risk.Score != 3 || len(s.Risk.Reasons) != 2 ||
		s.Risk.Reasons[0] != "ATTENDANCE_WARNING" || s.Risk.Reasons[1] != "DEBT:Discrete Mathematics" {
		t.Errorf("risk %+v", s.Risk)
	}
	if s.Achievements.Approved != 1 || s.Achievements.Pending != 1 || s.Achievements.Points != 30 {
		t.Errorf("achievements %+v", s.Achievements)
	}
	if s.Rank.GPA.Of != 20 || s.Rank.GPAPlus.Of != 20 || s.Rank.GPA.Place < 1 || s.Rank.GPA.Place > 20 {
		t.Errorf("rank %+v", s.Rank)
	}
	// 30 achievement points lift the golden student in gpa_plus mode (or leave the place unchanged)
	if s.Rank.GPAPlus.Place > s.Rank.GPA.Place {
		t.Errorf("gpa_plus place %d is worse than gpa place %d", s.Rank.GPAPlus.Place, s.Rank.GPA.Place)
	}
}

func TestSummaryOfAStudentWithoutStudyData(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	router := NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})
	w := testutil.DoJSON(t, router, "GET", "/api/v1/student/summary", "", testutil.LoginAs(t, m, "STUDENT"))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var raw map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &raw)
	if v, ok := raw["gpa"]; !ok || v != nil {
		t.Errorf("gpa must be present and null: %v", raw["gpa"])
	}
	for _, key := range []string{"semesterGpa", "attendanceRate"} {
		if _, ok := raw[key]; ok {
			t.Errorf("%s must be absent", key)
		}
	}
	var s summaryBody
	_ = json.Unmarshal(w.Body.Bytes(), &s)
	if s.CreditsEarned != 0 || s.Risk.Level != "LOW" || s.Risk.Score != 0 || s.Risk.Reasons == nil || len(s.Risk.Reasons) != 0 {
		t.Errorf("empty student: %+v", s)
	}
	if s.Rank.GPA.Place != 1 || s.Rank.GPA.Of != 1 {
		t.Errorf("alone in the group: %+v", s.Rank)
	}
}

type gradesBody struct {
	Items []struct {
		OfferingID string `json:"offeringId"`
		Subject    struct {
			Code    string `json:"code"`
			Name    string `json:"name"`
			Credits int    `json:"credits"`
		} `json:"subject"`
		TeacherName string   `json:"teacherName"`
		RK1         *float64 `json:"rk1"`
		RK2         *float64 `json:"rk2"`
		Exam        *float64 `json:"exam"`
		Total       *int     `json:"total"`
		Letter      *string  `json:"letter"`
		Points      *float64 `json:"points"`
	} `json:"items"`
	SemesterGPA *float64 `json:"semesterGpa"`
}

func semesterIDs(t *testing.T, router http.Handler, c *http.Cookie) (current, previous string) {
	t.Helper()
	var body struct {
		Items []struct {
			ID        string `json:"id"`
			IsCurrent bool   `json:"isCurrent"`
		} `json:"items"`
	}
	if w := getJSON(t, router, "/api/v1/semesters", c, &body); w.Code != 200 || len(body.Items) != 2 {
		t.Fatalf("semesters: %d %s", w.Code, w.Body.String())
	}
	if !body.Items[0].IsCurrent || body.Items[1].IsCurrent {
		t.Fatalf("newest first, the current one on top: %+v", body.Items)
	}
	return body.Items[0].ID, body.Items[1].ID
}

func TestGradesDefaultsToTheCurrentSemester(t *testing.T) {
	_, router, c := fullSeed(t)
	var g gradesBody
	if w := getJSON(t, router, "/api/v1/student/grades", c, &g); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if len(g.Items) != 4 || g.SemesterGPA != nil {
		t.Fatalf("current semester: %d items, semester gpa %v", len(g.Items), g.SemesterGPA)
	}
	for _, it := range g.Items {
		if it.RK1 == nil || it.RK2 != nil || it.Exam != nil || it.Total != nil || it.Letter != nil {
			t.Errorf("%s: RK1 only, no total expected: %+v", it.Subject.Code, it)
		}
	}
}

func TestGradesOfAPreviousSemester(t *testing.T) {
	_, router, c := fullSeed(t)
	_, prev := semesterIDs(t, router, c)
	var g gradesBody
	if w := getJSON(t, router, "/api/v1/student/grades?semesterId="+prev, c, &g); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	type want struct {
		total   int
		letter  string
		points  float64
		credits int
	}
	golden := map[string]want{
		"ALG": {85, "B+", 3.33, 5}, "DB": {68, "C", 2, 3}, "WEB": {97, "A", 4, 4}, "DM": {48, "FX", 0.5, 3},
	}
	if len(g.Items) != 4 {
		t.Fatalf("%d items", len(g.Items))
	}
	for _, it := range g.Items {
		w, ok := golden[it.Subject.Code]
		if !ok || it.Total == nil || *it.Total != w.total || *it.Letter != w.letter || *it.Points != w.points || it.Subject.Credits != w.credits {
			t.Errorf("%s: %+v", it.Subject.Code, it)
		}
		if it.TeacherName == "" || it.RK1 == nil || it.RK2 == nil || it.Exam == nil {
			t.Errorf("%s: components and teacher expected", it.Subject.Code)
		}
	}
	if g.SemesterGPA == nil || *g.SemesterGPA != 2.68 {
		t.Errorf("semester gpa %v, want 2.68", g.SemesterGPA)
	}
	// rows are sorted by subject name
	for i := 1; i < len(g.Items); i++ {
		if g.Items[i-1].Subject.Name > g.Items[i].Subject.Name {
			t.Errorf("not sorted by subject: %s before %s", g.Items[i-1].Subject.Name, g.Items[i].Subject.Name)
		}
	}
}

func TestGradesSemesterParameter(t *testing.T) {
	_, router, c := fullSeed(t)
	if w := getJSON(t, router, "/api/v1/student/grades?semesterId=not-a-uuid", c, nil); w.Code != 422 {
		t.Errorf("invalid id: %d", w.Code)
	} else if b := decodeErr(t, w); b.Error.Fields["semesterId"] != "invalid" {
		t.Errorf("fields %+v", b.Error.Fields)
	}
	if w := getJSON(t, router, "/api/v1/student/grades?semesterId=00000000-0000-0000-0000-000000000000", c, nil); w.Code != 404 {
		t.Errorf("unknown semester: %d", w.Code)
	}
}

func TestGPATrend(t *testing.T) {
	_, router, c := fullSeed(t)
	var body struct {
		Items []struct {
			SemesterID string  `json:"semesterId"`
			Name       string  `json:"name"`
			GPA        float64 `json:"gpa"`
		} `json:"items"`
	}
	if w := getJSON(t, router, "/api/v1/student/gpa-trend", c, &body); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	_, prev := semesterIDs(t, router, c)
	if len(body.Items) != 1 || body.Items[0].SemesterID != prev || body.Items[0].GPA != 2.68 || body.Items[0].Name == "" {
		t.Errorf("trend %+v", body.Items)
	}
}

func TestThresholdsComeFromTheDatabase(t *testing.T) {
	app, router, c := fullSeed(t)
	// with attendance warning at 70 the golden attendance of 78.9% is no longer a warning: only the debt remains
	if _, err := app.DB.Exec(context.Background(),
		`update settings set value = jsonb_set(value, '{att_warn}', '70') where key = 'risk'`); err != nil {
		t.Fatal(err)
	}
	var s summaryBody
	getJSON(t, router, "/api/v1/student/summary", c, &s)
	if s.Risk.Score != 2 || len(s.Risk.Reasons) != 1 || s.Risk.Reasons[0] != "DEBT:Discrete Mathematics" {
		t.Errorf("risk after changing settings: %+v", s.Risk)
	}
}

func TestStudentAreaIsForStudentsOnly(t *testing.T) {
	app, router, _ := fullSeed(t)
	teacher := testutil.CookieFor(t, app, "teacher@demo.kz")
	if w := getJSON(t, router, "/api/v1/student/summary", teacher, nil); w.Code != 403 {
		t.Errorf("teacher: %d", w.Code)
	}
	// /semesters is open to every authenticated role
	if w := getJSON(t, router, "/api/v1/semesters", teacher, nil); w.Code != 200 {
		t.Errorf("teacher /semesters: %d", w.Code)
	}
}
