package handler

import (
	"context"
	"net/http"
	"testing"

	"sps/internal/auth"
	"sps/internal/testutil"
)

// minimalWithStudy builds a small dataset on SeedMinimal, without the demo seed: one completed semester
// with one subject graded 90/90/90 for the minimal student, and a second student of the same group who
// has no grades yet but 100 approved achievement points.
func minimalWithStudy(t *testing.T) (*testutil.App, testutil.Minimal, http.Handler, string) {
	t.Helper()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := app.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var semID, subjID, offID, secondID string
	scan := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := app.DB.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	scan(&semID, `insert into semesters (name, start_date, end_date, is_current) values ('Done', '2025-02-01', '2025-06-01', false) returning id`)
	scan(&subjID, `insert into subjects (code, name, credits) values ('X1', 'Subject One', 4) returning id`)
	scan(&offID, `insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id`,
		subjID, m.GroupID, m.TeacherID, semID)
	for _, kind := range []string{"RK1", "RK2", "EXAM"} {
		exec(`insert into grades (student_id, offering_id, kind, score) values ($1, $2, $3::grade_kind, 90)`, m.StudentID, offID, kind)
	}
	hash, _ := auth.HashPassword("x")
	scan(&secondID, `insert into users (email, password_hash, full_name, role) values ('second@demo.kz', $1, 'Second Student', 'STUDENT') returning id`, hash)
	exec(`insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, 'S-002', 2023)`, secondID, m.GroupID)
	exec(`insert into achievements (student_id, type, title, date, level, status, points)
		values ($1, 'OLYMPIAD', 'Won', current_date, 'WINNER', 'APPROVED', 100)`, secondID)
	router := NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})
	return app, m, router, secondID
}

func TestRatingWithAStudentWithoutGPA(t *testing.T) {
	_, m, router, secondID := minimalWithStudy(t)
	c := testutil.LoginAs(t, m, auth.RoleStudent)

	var plain ratingBody
	if w := getJSON(t, router, "/api/v1/student/rating", c, &plain); w.Code != 200 || len(plain.Items) != 2 {
		t.Fatalf("%d, %d rows", w.Code, len(plain.Items))
	}
	// a student without a completed offering is ranked with GPA 0 (docs/architecture.md#domain-calculations)
	if plain.Items[0].StudentID != m.StudentID || plain.Items[0].GPA != 3.67 || plain.Items[0].Rank != 1 {
		t.Errorf("first row: %+v", plain.Items[0])
	}
	if second := plain.Items[1]; second.StudentID != secondID || second.GPA != 0 || second.Rank != 2 || second.Points != 100 {
		t.Errorf("second row: %+v", second)
	}

	// gpa_plus gives the second student the full bonus (settings.rating: bonus_max 1.0, cap 100)
	var plus ratingBody
	getJSON(t, router, "/api/v1/student/rating?mode=gpa_plus", c, &plus)
	if plus.Items[1].Score != 1.0 || plus.Items[0].Score != 3.67 {
		t.Errorf("gpa_plus scores: %+v", plus.Items)
	}
	if !plus.Items[0].IsMe || plus.Me.StudentID != m.StudentID {
		t.Errorf("me: %+v", plus.Me)
	}
}

func TestSummaryOfAStudentOnASmallDataset(t *testing.T) {
	_, m, router, _ := minimalWithStudy(t)
	var s summaryBody
	getJSON(t, router, "/api/v1/student/summary", testutil.LoginAs(t, m, auth.RoleStudent), &s)
	if s.GPA == nil || *s.GPA != 3.67 || s.CreditsEarned != 4 {
		t.Errorf("gpa %v credits %d", s.GPA, s.CreditsEarned)
	}
	if s.Rank.GPA.Place != 1 || s.Rank.GPA.Of != 2 {
		t.Errorf("rank %+v", s.Rank)
	}
	if s.AttendanceRate != nil || s.Risk.Level != "LOW" {
		t.Errorf("no attendance, no debts: rate %v risk %+v", s.AttendanceRate, s.Risk)
	}
}

func TestGradesSemesterFilterOnASmallDataset(t *testing.T) {
	_, m, router, _ := minimalWithStudy(t)
	c := testutil.LoginAs(t, m, auth.RoleStudent)
	var sems struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	getJSON(t, router, "/api/v1/semesters", c, &sems)
	if len(sems.Items) != 1 || sems.Items[0].Name != "Done" {
		t.Fatalf("semesters %+v", sems.Items)
	}
	// no current semester: the default has nothing to show, an explicit one does
	var g gradesBody
	getJSON(t, router, "/api/v1/student/grades", c, &g)
	if len(g.Items) != 0 {
		t.Errorf("default semester: %d rows", len(g.Items))
	}
	getJSON(t, router, "/api/v1/student/grades?semesterId="+sems.Items[0].ID, c, &g)
	if len(g.Items) != 1 || g.Items[0].Total == nil || *g.Items[0].Total != 90 || *g.Items[0].Letter != "A-" {
		t.Errorf("explicit semester: %+v", g.Items)
	}
	if g.SemesterGPA == nil || *g.SemesterGPA != 3.67 {
		t.Errorf("semester gpa %v", g.SemesterGPA)
	}
}

func TestMissingSettingFieldFailsLoudly(t *testing.T) {
	app, router, c := fullSeed(t)
	// without att_warn the warning tier would silently be 0: the request must fail, not quietly change results
	if _, err := app.DB.Exec(context.Background(), `update settings set value = value - 'att_warn' where key = 'risk'`); err != nil {
		t.Fatal(err)
	}
	if w := getJSON(t, router, "/api/v1/student/summary", c, nil); w.Code != 500 {
		t.Fatalf("status %d, want 500", w.Code)
	}
}

func TestGoldenGpaPlusScoreIs298(t *testing.T) {
	_, router, c := fullSeed(t)
	var r ratingBody
	getJSON(t, router, "/api/v1/student/rating?mode=gpa_plus", c, &r)
	for _, it := range r.Items {
		if it.IsMe && it.Score != 2.98 {
			t.Errorf("golden gpa_plus score %v, want 2.98 (2.6767 + 1.0 × 30 / 100)", it.Score)
		}
	}
	if r.Me.Score != 2.98 {
		t.Errorf("me score %v", r.Me.Score)
	}
}
