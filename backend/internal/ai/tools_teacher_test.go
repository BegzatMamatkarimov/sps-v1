package ai

import (
	"context"
	"encoding/json"
	"testing"

	"sps/internal/auth"
	"sps/internal/seed"
	"sps/internal/service"
	"sps/internal/testutil"
)

func teacherServices(app *testutil.App) Services {
	s := services(app)
	s.Teacher = service.NewTeacher(app.DB, s.Performance)
	return s
}

func queryStrings(t *testing.T, app *testutil.App, sql string, args ...any) []string {
	t.Helper()
	rows, err := app.DB.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func TestTeacherToolsSeeOnlyOwnOfferings(t *testing.T) {
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	r := DefaultRegistry(teacherServices(app))
	teachers := queryStrings(t, app, "select id from users where role = 'TEACHER' order by email")
	if len(teachers) < 2 {
		t.Fatalf("need two teachers, have %d", len(teachers))
	}
	const ownSubjects = `select distinct sub.name from offerings o join subjects sub on sub.id = o.subject_id
		join semesters s on s.id = o.semester_id where s.is_current and o.teacher_id = $1`

	checked := 0
	for _, id := range teachers {
		a := auth.Actor{UserID: id, Role: auth.RoleTeacher}
		own := map[string]bool{}
		for _, n := range queryStrings(t, app, ownSubjects, id) {
			own[n] = true
		}
		var stats offeringsResult
		call(t, r, a, "get_offering_stats", "", &stats)
		items, _ := json.Marshal(stats.Items)
		var rows []service.OfferingStatsDTO
		if err := json.Unmarshal(items, &rows); err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if !own[row.Subject] {
				t.Fatalf("teacher %s sees a foreign subject %q", id, row.Subject)
			}
			if row.StudentCount == 0 {
				t.Fatalf("offering without students: %+v", row)
			}
		}
		// a subject this teacher does not teach returns nothing
		for _, other := range queryStrings(t, app, `select distinct sub.name from offerings o join subjects sub on sub.id = o.subject_id
			join semesters s on s.id = o.semester_id where s.is_current and o.teacher_id <> $1`, id) {
			if own[other] {
				continue
			}
			var res offeringsResult
			call(t, r, a, "get_offering_stats", `{"subject":"`+other+`"}`, &res)
			if res.Count != 0 {
				t.Fatalf("teacher %s got stats of the foreign subject %q", id, other)
			}
			checked++
			break
		}

		// at-risk: every student belongs to a group the teacher teaches
		groups := map[string]bool{}
		for _, g := range queryStrings(t, app, `select distinct g.name from offerings o join groups g on g.id = o.group_id
			join semesters s on s.id = o.semester_id where s.is_current and o.teacher_id = $1`, id) {
			groups[g] = true
		}
		var risk atRiskResult
		call(t, r, a, "get_students_at_risk", "", &risk)
		if risk.Count < len(risk.Items) {
			t.Fatalf("count %d < items %d", risk.Count, len(risk.Items))
		}
		for _, s := range risk.Items {
			if !groups[s.Group] || s.Level == "LOW" || s.Name == "" {
				t.Fatalf("teacher %s: unexpected at-risk row %+v", id, s)
			}
		}
	}
	if checked == 0 {
		t.Fatal("the demo data has no subject that one teacher does not teach: the isolation check did not run")
	}
}

func TestTeacherToolsAreForTeachersOnly(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	r := DefaultRegistry(teacherServices(app))
	for _, name := range []string{"get_students_at_risk", "get_offering_stats"} {
		res := r.Call(context.Background(), auth.Actor{UserID: m.StudentID, Role: auth.RoleStudent}, name, "{}")
		if !res.IsError {
			t.Fatalf("a student called %s: %s", name, res.Content)
		}
	}
	var names []string
	for _, s := range r.Specs(auth.RoleTeacher) {
		names = append(names, s.Name)
	}
	if len(names) != 3 {
		t.Fatalf("teacher tools = %v", names)
	}
	a := auth.Actor{UserID: m.TeacherID, Role: auth.RoleTeacher}
	var risk atRiskResult
	if res := call(t, r, a, "get_students_at_risk", "", &risk); res.IsError || risk.Count != 0 || risk.Items == nil {
		t.Fatalf("empty teacher: %s", res.Content)
	}
}
