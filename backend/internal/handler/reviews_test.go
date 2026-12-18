package handler

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"sps/internal/service"
)

func (e *achEnv) review(t *testing.T, id, b string) (int, []byte) {
	t.Helper()
	return e.do(t, "POST", "/api/v1/achievements/"+id+"/review", b, e.advisor)
}

func TestApproveSetsPointsReviewerAndTime(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	code, raw := e.review(t, a.ID, `{"decision":"APPROVE","comment":"Well done"}`)
	got := decode(t, raw)
	if code != 200 || got.Status != "APPROVED" || got.Points != 30 || got.ReviewerName == nil || *got.ReviewerName != "Advisor Demo" ||
		got.ReviewedAt == nil || got.ReviewComment == nil || *got.ReviewComment != "Well done" {
		t.Fatalf("%d %s", code, raw)
	}
	var reviewer string
	_ = e.app.DB.QueryRow(context.Background(), "select reviewed_by::text from achievements where id = $1", a.ID).Scan(&reviewer)
	if reviewer != e.m.AdvisorID {
		t.Errorf("reviewer %s", reviewer)
	}
	// the student sees the result
	if _, raw := e.do(t, "GET", "/api/v1/achievements/"+a.ID, "", e.student); decode(t, raw).Points != 30 {
		t.Errorf("student view: %s", raw)
	}
}

func TestApprovePointsFollowTheTableAndTheCorrectedLevel(t *testing.T) {
	e := newAchEnv(t)
	for level, want := range map[string]int{"PARTICIPANT": 5, "FINALIST": 10, "PRIZE": 20, "WINNER": 30} {
		a := e.create(t, e.student, body("SPORT", level, ""))
		if _, raw := e.review(t, a.ID, `{"decision":"APPROVE"}`); decode(t, raw).Points != want {
			t.Errorf("%s: %s", level, raw)
		}
	}
	// the advisor corrects the level: the points follow the corrected one and the level is stored
	a := e.create(t, e.student, body("OLYMPIAD", "PARTICIPANT", ""))
	code, raw := e.review(t, a.ID, `{"decision":"APPROVE","level":"PRIZE"}`)
	if got := decode(t, raw); code != 200 || got.Level != "PRIZE" || got.Points != 20 {
		t.Errorf("corrected level: %d %s", code, raw)
	}
	// the numbers come from the table, not from the code
	if _, err := e.app.DB.Exec(context.Background(), `update achievement_points set points = 77 where type = 'CERTIFICATE' and level = 'WINNER'`); err != nil {
		t.Fatal(err)
	}
	c := e.create(t, e.student, body("CERTIFICATE", "WINNER", ""))
	if _, raw := e.review(t, c.ID, `{"decision":"APPROVE"}`); decode(t, raw).Points != 77 {
		t.Errorf("points from a changed table: %s", raw)
	}
}

func TestRejectNeedsAComment(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	code, raw := e.review(t, a.ID, `{"decision":"REJECT"}`)
	var b errBody
	_ = json.Unmarshal(raw, &b)
	if code != 422 || b.Error.Fields["comment"] != "required" {
		t.Fatalf("%d %s", code, raw)
	}
	// still pending: nothing was changed by the failed request
	if _, raw := e.do(t, "GET", "/api/v1/achievements/"+a.ID, "", e.student); decode(t, raw).Status != "PENDING" {
		t.Error("a rejected request changed the status")
	}
	code, raw = e.review(t, a.ID, `{"decision":"REJECT","comment":"No proof attached"}`)
	got := decode(t, raw)
	if code != 200 || got.Status != "REJECTED" || got.Points != 0 || got.ReviewComment == nil || *got.ReviewComment != "No proof attached" || got.ReviewerName == nil {
		t.Errorf("reject: %d %s", code, raw)
	}
}

func TestReviewValidationAndAccess(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	for _, bad := range []string{`{}`, `{"decision":"MAYBE"}`, `{"decision":"APPROVE","level":"GOD"}`} {
		if code, _ := e.review(t, a.ID, bad); code != 422 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	// the advisor of another group cannot even see it: 404
	if code, _ := e.do(t, "POST", "/api/v1/achievements/"+a.ID+"/review", `{"decision":"APPROVE"}`, e.foreignAdvisor); code != 404 {
		t.Errorf("advisor of another group: %d", code)
	}
	// the student, the dean and a teacher may not review at all
	if code, _ := e.do(t, "POST", "/api/v1/achievements/"+a.ID+"/review", `{"decision":"APPROVE"}`, e.student); code != 403 {
		t.Errorf("student: %d", code)
	}
	if code, _ := e.do(t, "POST", "/api/v1/achievements/"+a.ID+"/review", `{"decision":"APPROVE"}`, e.dean); code != 403 {
		t.Errorf("dean: %d", code)
	}
	if code, _ := e.do(t, "POST", "/api/v1/achievements/not-a-uuid/review", `{"decision":"APPROVE"}`, e.advisor); code != 404 {
		t.Errorf("malformed id: %d", code)
	}
}

func TestSecondReviewIsAConflict(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	if code, _ := e.review(t, a.ID, `{"decision":"APPROVE"}`); code != 200 {
		t.Fatalf("first: %d", code)
	}
	for _, b := range []string{`{"decision":"APPROVE"}`, `{"decision":"REJECT","comment":"changed my mind"}`} {
		if code, _ := e.review(t, a.ID, b); code != 409 {
			t.Errorf("second review %s: %d", b, code)
		}
	}
	var status string
	var points int
	_ = e.app.DB.QueryRow(context.Background(), "select status::text, points from achievements where id = $1", a.ID).Scan(&status, &points)
	if status != "APPROVED" || points != 30 {
		t.Errorf("the first decision must stand: %s %d", status, points)
	}
}

func TestConcurrentReviewsOnlyOneWins(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i], _ = e.review(t, a.ID, `{"decision":"APPROVE"}`)
		}(i)
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, c := range codes {
		switch c {
		case 200:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != len(codes)-1 {
		t.Errorf("codes %v: want one 200 and %d x 409", codes, len(codes)-1)
	}
}

func TestInboxShowsOwnGroupOnly(t *testing.T) {
	e := newAchEnv(t)
	first := e.create(t, e.student, body("SPORT", "PARTICIPANT", ""))
	second := e.create(t, e.other, body("OLYMPIAD", "PRIZE", ""))
	// a student of another group: not in the inbox of this advisor
	ctx := context.Background()
	var g2, st2 string
	_ = e.app.DB.QueryRow(ctx, "select id::text from groups where name = 'IS-23-2'").Scan(&g2)
	_ = e.app.DB.QueryRow(ctx, `insert into users (email, password_hash, full_name, role) values ('far@demo.kz', 'x', 'Far Student', 'STUDENT') returning id::text`).Scan(&st2)
	if _, err := e.app.DB.Exec(ctx, `insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, 'S-9', 2023)`, st2, g2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.app.DB.Exec(ctx, `insert into achievements (student_id, type, title, date, level) values ($1, 'SPORT', 'Elsewhere', current_date, 'WINNER')`, st2); err != nil {
		t.Fatal(err)
	}

	list := func(path string) []service.AchievementDTO {
		_, raw := e.do(t, "GET", path, "", e.advisor)
		var l struct {
			Items []service.AchievementDTO `json:"items"`
			Total int                      `json:"total"`
		}
		_ = json.Unmarshal(raw, &l)
		if l.Total != len(l.Items) {
			t.Errorf("total %d, items %d", l.Total, len(l.Items))
		}
		return l.Items
	}
	pending := list("/api/v1/advisor/reviews") // PENDING by default, oldest first
	if len(pending) != 2 || pending[0].ID != first.ID || pending[1].ID != second.ID {
		t.Fatalf("inbox: %+v", pending)
	}
	if pending[0].StudentName != "Student Demo" || pending[1].StudentName != "Other Student" {
		t.Errorf("student names: %q %q", pending[0].StudentName, pending[1].StudentName)
	}
	e.review(t, first.ID, `{"decision":"APPROVE"}`)
	e.review(t, second.ID, `{"decision":"REJECT","comment":"Nope"}`)
	if got := list("/api/v1/advisor/reviews"); len(got) != 0 {
		t.Errorf("pending after both decisions: %d", len(got))
	}
	approved := list("/api/v1/advisor/reviews?status=APPROVED")
	rejected := list("/api/v1/advisor/reviews?status=REJECTED")
	if len(approved) != 1 || approved[0].ID != first.ID || len(rejected) != 1 || rejected[0].ID != second.ID {
		t.Errorf("approved %d, rejected %d", len(approved), len(rejected))
	}
	if code, _ := e.do(t, "GET", "/api/v1/advisor/reviews?status=BOGUS", "", e.advisor); code != 422 {
		t.Errorf("invalid status: %d", code)
	}
	// the other advisor sees only their own group's item
	_, raw := e.do(t, "GET", "/api/v1/advisor/reviews", "", e.foreignAdvisor)
	var far struct{ Items []service.AchievementDTO }
	_ = json.Unmarshal(raw, &far)
	if len(far.Items) != 1 || far.Items[0].Title != "Elsewhere" {
		t.Errorf("other advisor's inbox: %s", raw)
	}
}

func TestInboxCarriesThePointsTable(t *testing.T) {
	e := newAchEnv(t)
	if _, err := e.app.DB.Exec(context.Background(), `update achievement_points set points = 42 where type = 'SPORT' and level = 'PRIZE'`); err != nil {
		t.Fatal(err)
	}
	_, raw := e.do(t, "GET", "/api/v1/advisor/reviews", "", e.advisor)
	var l struct {
		Points map[string]map[string]int `json:"points"`
	}
	_ = json.Unmarshal(raw, &l)
	if l.Points["SPORT"]["PRIZE"] != 42 || l.Points["HACKATHON"]["WINNER"] != 30 || len(l.Points) != 5 || len(l.Points["OLYMPIAD"]) != 4 {
		t.Errorf("points table: %s", raw)
	}
}
