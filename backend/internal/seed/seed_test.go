package seed_test

import (
	"context"
	"testing"

	"sps/internal/seed"
	"sps/internal/service"
	"sps/internal/store"
	"sps/internal/testutil"
)

func count(t *testing.T, app *testutil.App, sql string) int {
	t.Helper()
	var n int
	if err := app.DB.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSeedPeopleAndReference(t *testing.T) {
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	for role, want := range map[string]int{"STUDENT": 60, "TEACHER": 6, "ADVISOR": 3, "DEAN": 1} {
		if got := count(t, app, "select count(*) from users where role = '"+role+"'"); got != want {
			t.Errorf("%s: got %d, want %d", role, got, want)
		}
	}
	for sql, want := range map[string]int{
		"select count(*) from groups":                           3,
		"select count(*) from faculties":                        1,
		"select count(*) from teacher_profiles":                 6,
		"select count(*) from student_profiles":                 60,
		"select count(*) from grade_scale":                      12,
		"select count(*) from achievement_points":               20,
		"select count(*) from settings":                         6,
		"select count(distinct full_name) from users":           70,
		"select count(distinct group_id) from student_profiles": 3,
	} {
		if got := count(t, app, sql); got != want {
			t.Errorf("%s: got %d, want %d", sql, got, want)
		}
	}
	// every group has 20 students and an ADVISOR as its advisor
	if got := count(t, app, `select count(*) from groups g join users u on u.id = g.advisor_id
		where u.role = 'ADVISOR' and (select count(*) from student_profiles sp where sp.group_id = g.id) = 20`); got != 3 {
		t.Errorf("groups with 20 students and an advisor: %d", got)
	}
}

func TestDemoAccountsCanLogIn(t *testing.T) {
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	svc := service.NewAuth(store.New(app.DB), testutil.JWTSecret)
	for email, role := range map[string]string{
		"student@demo.kz": "STUDENT", "teacher@demo.kz": "TEACHER", "advisor@demo.kz": "ADVISOR", "dean@demo.kz": "DEAN",
	} {
		u, tok, err := svc.Login(context.Background(), email, "demo1234")
		if err != nil || tok == "" || string(u.Role) != role {
			t.Errorf("%s: user %+v err %v", email, u, err)
		}
	}
	u, _, _ := svc.Login(context.Background(), "student@demo.kz", "demo1234")
	if u.Group == nil || u.Group.Name != "IS-23-1" {
		t.Errorf("golden student group: %+v", u.Group)
	}
	a, _, _ := svc.Login(context.Background(), "advisor@demo.kz", "demo1234")
	var advisorOf string
	if err := app.DB.QueryRow(context.Background(), "select name from groups where advisor_id = $1", a.ID).Scan(&advisorOf); err != nil || advisorOf != "IS-23-1" {
		t.Errorf("advisor@demo.kz advises %q (%v)", advisorOf, err)
	}
}

func TestSeedIsRepeatable(t *testing.T) {
	app := testutil.NewApp(t)
	tables := []string{"users", "faculties", "groups", "student_profiles", "teacher_profiles", "grade_scale", "achievement_points",
		"settings", "semesters", "subjects", "offerings", "grades", "attendance", "events", "achievements", "hackathon_details"}
	snapshot := func() map[string]int {
		m := map[string]int{}
		for _, tb := range tables {
			m[tb] = count(t, app, "select count(*) from "+tb)
		}
		return m
	}
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	first := snapshot()
	var email1 string
	_ = app.DB.QueryRow(context.Background(), "select string_agg(email, ',' order by email) from users").Scan(&email1)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	second := snapshot()
	for _, tb := range tables {
		if first[tb] != second[tb] {
			t.Errorf("%s: %d rows after the first run, %d after the second", tb, first[tb], second[tb])
		}
	}
	var email2 string
	_ = app.DB.QueryRow(context.Background(), "select string_agg(email, ',' order by email) from users").Scan(&email2)
	if email1 != email2 {
		t.Error("user set differs between runs")
	}
}
