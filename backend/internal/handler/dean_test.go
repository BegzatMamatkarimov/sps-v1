package handler

import (
	"encoding/json"
	"testing"
)

type deanAnalytics struct {
	Totals struct {
		Students       int
		AvgGPA         *float64 `json:"avgGpa"`
		AttendanceRate *float64
		AtRisk         int
	}
	Groups []struct {
		ID, Name string
		Course   int
		Students int
		AvgGPA   *float64 `json:"avgGpa"`
		Risk     struct{ Low, Medium, High int }
		Points   int
	}
	GradeDistribution []struct {
		Letter string
		Count  int
	}
	AchievementsByType []struct {
		Type  string
		Count int
	}
	TopStudents []struct {
		Rank      int
		StudentID string
		FullName  string
		GroupName string
		Score     float64
	}
}

func TestDeanAnalyticsOnTheDemoFaculty(t *testing.T) {
	e := newStaffEnv(t)
	code, body := e.get("/api/v1/dean/analytics", "dean@demo.kz")
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	var a deanAnalytics
	_ = json.Unmarshal(body, &a)
	if a.Totals.Students != 60 || len(a.Groups) != 3 || a.Totals.AvgGPA == nil || a.Totals.AttendanceRate == nil {
		t.Fatalf("totals = %s", body)
	}
	students, atRisk, points := 0, 0, 0
	for _, g := range a.Groups {
		students += g.Students
		atRisk += g.Risk.Medium + g.Risk.High
		points += g.Points
		if g.Students != 20 || g.Risk.Low+g.Risk.Medium+g.Risk.High != g.Students || g.AvgGPA == nil {
			t.Fatalf("group %s = %+v", g.Name, g)
		}
	}
	if students != 60 || atRisk != a.Totals.AtRisk || atRisk == 0 {
		t.Fatalf("groups add up to %d students, %d at risk (totals %d)", students, atRisk, a.Totals.AtRisk)
	}
	// the chart always has every type and every letter, best letter first
	if len(a.AchievementsByType) != 5 || a.AchievementsByType[0].Type != "HACKATHON" {
		t.Fatalf("types = %+v", a.AchievementsByType)
	}
	approved := 0
	for _, c := range a.AchievementsByType {
		approved += c.Count
	}
	var n int
	_ = e.app.DB.QueryRow(t.Context(), "select count(*) from achievements where status = 'APPROVED'").Scan(&n)
	if approved != n || n == 0 {
		t.Fatalf("approved by type %d vs %d in the table", approved, n)
	}
	if len(a.GradeDistribution) != 12 || a.GradeDistribution[0].Letter != "A" || a.GradeDistribution[11].Letter != "F" {
		t.Fatalf("distribution = %+v", a.GradeDistribution)
	}
	// the previous semester has full grades: its distribution counts every completed offering
	prev := e.id("select id from semesters where not is_current order by start_date desc limit 1")
	_, body = e.get("/api/v1/dean/analytics?semesterId="+prev, "dean@demo.kz")
	var past deanAnalytics
	_ = json.Unmarshal(body, &past)
	var letters, completed int
	for _, c := range past.GradeDistribution {
		letters += c.Count
	}
	_ = e.app.DB.QueryRow(t.Context(), `select count(*) from (select student_id, offering_id from grades g join offerings o on o.id = g.offering_id
		where o.semester_id = $1 group by student_id, offering_id having count(*) = 3) x`, prev).Scan(&completed)
	if letters == 0 || letters != completed {
		t.Fatalf("letters %d vs completed offerings %d", letters, completed)
	}
	// the top five are the faculty's best in gpa_plus: ordered, from several groups
	if len(a.TopStudents) != 5 || a.TopStudents[0].Rank != 1 {
		t.Fatalf("top = %+v", a.TopStudents)
	}
	groupsSeen := map[string]bool{}
	for i, r := range a.TopStudents {
		groupsSeen[r.GroupName] = true
		if i > 0 && (r.Score > a.TopStudents[i-1].Score || r.Rank < a.TopStudents[i-1].Rank) {
			t.Fatalf("the top is not ordered at %d: %+v", i, a.TopStudents)
		}
	}
	if len(groupsSeen) < 2 {
		t.Fatalf("the top five must come from the whole faculty, not one group: %v", groupsSeen)
	}
	// nobody of a single course (what the golden student sees) beats the faculty's best
	var course struct{ Items []struct{ Score float64 } }
	_, rb := e.get("/api/v1/student/rating?mode=gpa_plus&scope=course", "student@demo.kz")
	_ = json.Unmarshal(rb, &course)
	if course.Items[0].Score > a.TopStudents[0].Score {
		t.Fatalf("the faculty's best %v is below the course's best %v", a.TopStudents[0].Score, course.Items[0].Score)
	}
	if code, _ := e.get("/api/v1/dean/analytics?semesterId="+noSuchID, "dean@demo.kz"); code != 404 {
		t.Fatalf("unknown semester: %d", code)
	}
}

type deanStudents struct {
	Items []struct {
		StudentID, FullName, GroupName string
		GPA                            *float64
		Risk                           struct{ Level string }
		Points                         int
	}
	Total int
}

func TestDeanStudentsFiltersAndPaging(t *testing.T) {
	e := newStaffEnv(t)
	get := func(q string) (int, deanStudents) {
		code, body := e.get("/api/v1/dean/students"+q, "dean@demo.kz")
		var s deanStudents
		_ = json.Unmarshal(body, &s)
		return code, s
	}
	_, first := get("")
	if first.Total != 60 || len(first.Items) != 20 {
		t.Fatalf("default page: %d of %d", len(first.Items), first.Total)
	}
	_, third := get("?page=4&limit=15")
	if third.Total != 60 || len(third.Items) != 15 {
		t.Fatalf("page 4 of 15: %d of %d", len(third.Items), third.Total)
	}
	_, beyond := get("?page=9")
	if beyond.Total != 60 || len(beyond.Items) != 0 {
		t.Fatalf("beyond the end: %d", len(beyond.Items))
	}
	seen := map[string]bool{}
	for _, p := range []string{"?page=1&limit=15", "?page=2&limit=15", "?page=3&limit=15", "?page=4&limit=15"} {
		_, s := get(p)
		for _, it := range s.Items {
			if seen[it.StudentID] {
				t.Fatalf("%s listed twice", it.FullName)
			}
			seen[it.StudentID] = true
		}
	}
	if len(seen) != 60 {
		t.Fatalf("pages cover %d students", len(seen))
	}
	group := e.id("select id from groups where name = 'IS-23-2'")
	_, g2 := get("?groupId=" + group)
	if g2.Total != 20 {
		t.Fatalf("group filter: %d", g2.Total)
	}
	for _, it := range g2.Items {
		if it.GroupName != "IS-23-2" {
			t.Fatalf("group filter leaked %s", it.GroupName)
		}
	}
	_, high := get("?risk=MEDIUM&limit=100")
	if high.Total == 0 || high.Total >= 60 {
		t.Fatalf("risk filter: %d", high.Total)
	}
	for _, it := range high.Items {
		if it.Risk.Level != "MEDIUM" {
			t.Fatalf("risk filter leaked %s", it.Risk.Level)
		}
	}
	_, found := get("?q=%D0%BA%D0%B0%D1%81%D1%8B%D0%BC%D0%BE%D0%B2%D0%B0") // "касымова"
	if found.Total != 1 || found.Items[0].GPA == nil || *found.Items[0].GPA != 2.68 {
		t.Fatalf("search: %+v", found)
	}
	for q, want := range map[string]int{"?page=0": 422, "?limit=101": 422, "?limit=abc": 422, "?risk=X": 422, "?groupId=abc": 422, "?groupId=" + noSuchID: 404} {
		if code, _ := get(q); code != want {
			t.Fatalf("%s: %d, want %d", q, code, want)
		}
	}
}

func TestDeanGroupsAndAccess(t *testing.T) {
	e := newStaffEnv(t)
	code, body := e.get("/api/v1/dean/groups", "dean@demo.kz")
	var g struct {
		Items []struct {
			Name, AdvisorName string
			Students          int
		}
	}
	_ = json.Unmarshal(body, &g)
	if code != 200 || len(g.Items) != 3 || g.Items[0].AdvisorName == "" || g.Items[0].Students != 20 {
		t.Fatalf("groups = %d %s", code, body)
	}
	for _, path := range []string{"/api/v1/dean/analytics", "/api/v1/dean/students", "/api/v1/dean/groups"} {
		for _, email := range []string{"student@demo.kz", "teacher@demo.kz", "advisor@demo.kz"} {
			if code, _ := e.get(path, email); code != 403 {
				t.Fatalf("%s as %s: %d", path, email, code)
			}
		}
	}
}
