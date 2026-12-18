package seed_test

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"sps/internal/seed"
	"sps/internal/testutil"
)

func seeded(t *testing.T) *testutil.App {
	t.Helper()
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	return app
}

// rows runs a query returning strings and joins the columns of every row.
func rows(t *testing.T, app *testutil.App, sql string, args ...any) []string {
	t.Helper()
	r, err := app.DB.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var out []string
	for r.Next() {
		vals, err := r.Values()
		if err != nil {
			t.Fatal(err)
		}
		line := ""
		for i, v := range vals {
			if i > 0 {
				line += "|"
			}
			line += fmt.Sprint(v)
		}
		out = append(out, line)
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func eq(t *testing.T, what string, got, want []string) {
	t.Helper()
	sort.Strings(got)
	sort.Strings(want)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s:\n got  %v\n want %v", what, got, want)
	}
}

const goldenGradesSQL = `
select sub.code, g.kind::text, g.score::int
from grades g
join users u on u.id = g.student_id
join offerings o on o.id = g.offering_id
join subjects sub on sub.id = o.subject_id
join semesters sm on sm.id = o.semester_id
where u.email = 'student@demo.kz' and sm.is_current = $1`

func TestGoldenStudentGrades(t *testing.T) {
	app := seeded(t)
	eq(t, "previous semester", rows(t, app, goldenGradesSQL, false), []string{
		"ALG|RK1|90", "ALG|RK2|85", "ALG|EXAM|82",
		"DB|RK1|70", "DB|RK2|76", "DB|EXAM|60",
		"WEB|RK1|96", "WEB|RK2|100", "WEB|EXAM|95",
		"DM|RK1|50", "DM|RK2|56", "DM|EXAM|40",
	})
	eq(t, "current semester (RK1 only)", rows(t, app, goldenGradesSQL, true), []string{
		"OS|RK1|78", "NET|RK1|84", "SE|RK1|71", "STAT|RK1|66",
	})
}

func TestGoldenStudentAttendance(t *testing.T) {
	app := seeded(t)
	const q = `
select a.status::text, count(*)
from attendance a
join users u on u.id = a.student_id
join offerings o on o.id = a.offering_id
join semesters sm on sm.id = o.semester_id
where u.email = 'student@demo.kz' and sm.is_current = $1
group by a.status`
	eq(t, "current semester", rows(t, app, q, true), []string{"PRESENT|28", "LATE|2", "ABSENT|8", "EXCUSED|2"})
	eq(t, "previous semester (all present)", rows(t, app, q, false), []string{"PRESENT|128"})
}

func TestStructure(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, "select count(*) from subjects"); got != 8 {
		t.Errorf("subjects: %d", got)
	}
	if got := count(t, app, "select count(*) from semesters where is_current"); got != 1 {
		t.Errorf("current semesters: %d", got)
	}
	eq(t, "offerings per group and semester", rows(t, app, `
		select g.name, sm.is_current::text, count(*) from offerings o
		join groups g on g.id = o.group_id join semesters sm on sm.id = o.semester_id group by 1, 2`),
		[]string{"IS-23-1|true|4", "IS-23-1|false|4", "IS-23-2|true|4", "IS-23-2|false|4", "CS-22-1|true|4", "CS-22-1|false|4"})

	eq(t, "IS-23-1 previous semester subjects", rows(t, app, `
		select sub.code from offerings o join groups g on g.id = o.group_id join semesters sm on sm.id = o.semester_id
		join subjects sub on sub.id = o.subject_id where g.name = 'IS-23-1' and not sm.is_current`),
		[]string{"ALG", "DB", "WEB", "DM"})

	for _, current := range []bool{true, false} {
		var n int
		if err := app.DB.QueryRow(context.Background(), `select count(*) from offerings o join users u on u.id = o.teacher_id
			join groups g on g.id = o.group_id join semesters sm on sm.id = o.semester_id
			where u.email = 'teacher@demo.kz' and g.name = 'IS-23-1' and sm.is_current = $1`, current).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n < 2 {
			t.Errorf("teacher@demo.kz teaches %d offerings of IS-23-1 (current=%v), want at least 2", n, current)
		}
	}
	// RK2 exists for about half of the current offerings; nothing in the current semester has an exam.
	if got := count(t, app, `select count(distinct g.offering_id) from grades g join offerings o on o.id = g.offering_id
		join semesters sm on sm.id = o.semester_id where sm.is_current and g.kind = 'RK2'`); got != 6 {
		t.Errorf("current offerings with RK2: %d, want 6 of 12", got)
	}
	if got := count(t, app, `select count(*) from grades g join offerings o on o.id = g.offering_id
		join semesters sm on sm.id = o.semester_id where sm.is_current and g.kind = 'EXAM'`); got != 0 {
		t.Errorf("exams in the current semester: %d", got)
	}
	// previous semester is complete: 60 students x 4 offerings x 3 kinds
	if got := count(t, app, `select count(*) from grades g join offerings o on o.id = g.offering_id
		join semesters sm on sm.id = o.semester_id where not sm.is_current`); got != 720 {
		t.Errorf("previous semester grades: %d, want 720", got)
	}
}

func TestAboutTwelvePercentAtRisk(t *testing.T) {
	app := seeded(t)
	// A proxy for risk: students with at least one failed subject (weighted total < 50) in the previous
	// semester. The real risk formula lives in the S3 domain package; the weights here match settings.score_weights.
	got := count(t, app, `select count(distinct student_id) from (
		select g.student_id, g.offering_id,
		       sum(g.score * case g.kind when 'EXAM' then 0.4 else 0.3 end) as total
		from grades g join offerings o on o.id = g.offering_id join semesters sm on sm.id = o.semester_id
		where not sm.is_current group by 1, 2) t where total < 50`)
	if got < 6 || got > 9 {
		t.Errorf("students with a debt: %d of 60, want about 12%% (6-9)", got)
	}
}

func TestSeedIsDeterministic(t *testing.T) {
	app := testutil.NewApp(t)
	sums := func() []string {
		if err := seed.Run(context.Background(), app.DB); err != nil {
			t.Fatal(err)
		}
		return rows(t, app, `select md5(string_agg(u.email || ':' || sub.code || ':' || g.kind::text || ':' || g.score::text, ',' order by u.email, sub.code, g.kind))
			from grades g join users u on u.id = g.student_id join offerings o on o.id = g.offering_id join subjects sub on sub.id = o.subject_id`)
	}
	a, b := sums(), sums()
	if a[0] != b[0] {
		t.Errorf("grades differ between runs: %s vs %s", a[0], b[0])
	}
}

func TestSemestersFollowTodayAndDoNotOverlap(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, `select count(*) from semesters where is_current and start_date <= current_date and end_date > current_date`); got != 1 {
		t.Errorf("the current semester must contain today: %d", got)
	}
	if got := count(t, app, `select count(*) from semesters p join semesters c on c.is_current and not p.is_current where p.end_date >= c.start_date`); got != 0 {
		t.Errorf("the previous semester overlaps the current one: %d", got)
	}
	// every session of the current semester is already in the past
	if got := count(t, app, `select count(*) from attendance a join offerings o on o.id = a.offering_id join semesters s on s.id = o.semester_id
		where s.is_current and a.date > current_date`); got != 0 {
		t.Errorf("sessions in the future: %d", got)
	}
}
