package handler

import (
	"encoding/json"
	"testing"

	"sps/internal/auth"
	"sps/internal/service"
	"sps/internal/store"
	"sps/internal/testutil"
)

func countNotices(t *testing.T, app *testutil.App, userID, kind string) int {
	t.Helper()
	var n int
	if err := app.DB.QueryRow(t.Context(), "select count(*) from notifications where user_id = $1 and kind = $2::notification_kind", userID, kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// setRiskState pins the remembered level of a student, as if the last check had seen it.
func setRiskState(t *testing.T, app *testutil.App, studentID, level string) {
	t.Helper()
	if _, err := app.DB.Exec(t.Context(), `insert into student_risk_state (student_id, level, method) values ($1, $2, 'RULES')
		on conflict (student_id) do update set level = excluded.level`, studentID, level); err != nil {
		t.Fatal(err)
	}
}

func TestReviewNotifiesTheStudent(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	if code, raw := e.review(t, a.ID, `{"decision":"APPROVE"}`); code != 200 {
		t.Fatalf("approve: %d %s", code, raw)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "ACHIEVEMENT_REVIEWED"); n != 1 {
		t.Fatalf("student notices %d", n)
	}
	var status string
	if err := e.app.DB.QueryRow(t.Context(), "select payload->>'status' from notifications where user_id = $1", e.m.StudentID).Scan(&status); err != nil || status != "APPROVED" {
		t.Errorf("payload status %q %v", status, err)
	}
	// a rejected review and a conflicting second review: one notice per decision that went through
	b := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	e.review(t, b.ID, `{"decision":"REJECT","comment":"no proof"}`)
	if code, _ := e.review(t, b.ID, `{"decision":"APPROVE"}`); code != 409 {
		t.Fatalf("second review %d", code)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "ACHIEVEMENT_REVIEWED"); n != 2 {
		t.Errorf("student notices after reject %d", n)
	}
	if n := countNotices(t, e.app, e.m.AdvisorID, "ACHIEVEMENT_REVIEWED"); n != 0 {
		t.Errorf("advisor got %d", n)
	}
}

func TestNewEventNotifiesEveryActiveStudent(t *testing.T) {
	e := newEventEnv(t)
	if _, err := e.app.DB.Exec(t.Context(), "update users set is_active = false where id = $1", e.otherID); err != nil {
		t.Fatal(err)
	}
	e.createEvent(t, eventBody("Autumn Hackathon", "HACKATHON", "2026-07-01", "2026-07-02", ""))
	if n := countNotices(t, e.app, e.m.StudentID, "EVENT_CREATED"); n != 1 {
		t.Errorf("active student got %d", n)
	}
	if n := countNotices(t, e.app, e.otherID, "EVENT_CREATED"); n != 0 {
		t.Errorf("inactive student got %d", n)
	}
	if n := countNotices(t, e.app, e.m.TeacherID, "EVENT_CREATED"); n != 0 {
		t.Errorf("teacher got %d", n)
	}
	// a rejected create (bad dates) tells nobody
	e.do(t, "POST", "/api/v1/events", eventBody("Bad", "HACKATHON", "2026-07-05", "2026-07-01", ""), e.dean)
	if n := countNotices(t, e.app, e.m.StudentID, "EVENT_CREATED"); n != 1 {
		t.Errorf("after invalid create %d", n)
	}
}

func TestGradeWriteAnnouncesARiskChange(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	setRiskState(t, e.app, e.student, "HIGH")
	path := "/api/v1/teacher/offerings/" + e.offering + "/grades"
	if w := e.do("PUT", path, gradeItems(cell(e.student, "RK1", "100"), cell(e.student, "RK2", "100"), cell(e.student, "EXAM", "100")), auth.RoleTeacher); w.Code != 200 {
		t.Fatalf("grades: %d %s", w.Code, w.Body)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Fatalf("student notices %d", n)
	}
	if n := countNotices(t, e.app, e.m.AdvisorID, "RISK_CHANGED"); n != 1 {
		t.Fatalf("advisor notices %d", n)
	}
	var from, to string
	if err := e.app.DB.QueryRow(t.Context(), "select payload->>'from', payload->>'to' from notifications where user_id = $1", e.student).Scan(&from, &to); err != nil || from != "HIGH" || to == "HIGH" {
		t.Errorf("payload %q → %q %v", from, to, err)
	}
	// the same data again changes nothing, so nothing is announced twice
	e.do("PUT", path, gradeItems(cell(e.student, "RK1", "100")), auth.RoleTeacher)
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Errorf("repeated write announced again: %d", n)
	}
	// a student of another teacher's group is not touched
	if n := countNotices(t, e.app, e.stranger, "RISK_CHANGED"); n != 0 {
		t.Errorf("stranger %d", n)
	}
}

func TestAttendanceWriteAnnouncesARiskChange(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	setRiskState(t, e.app, e.student, "HIGH")
	w := e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/attendance", `{"date":"2026-11-10","items":[{"studentId":"`+e.student+`","status":"PRESENT"}]}`, auth.RoleTeacher)
	if w.Code != 200 {
		t.Fatalf("attendance: %d %s", w.Code, w.Body)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Errorf("student notices %d", n)
	}
}

func TestFailedWriteAnnouncesNothing(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	setRiskState(t, e.app, e.student, "HIGH")
	// a student of another group is a validation error: nothing is written, nothing is announced
	w := e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/grades", gradeItems(cell(e.stranger, "RK1", "50")), auth.RoleTeacher)
	if w.Code != 422 {
		t.Fatalf("grades: %d", w.Code)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED") + countNotices(t, e.app, e.stranger, "RISK_CHANGED"); n != 0 {
		t.Errorf("notices %d", n)
	}
}

func TestSettingsChangeAnnouncesARiskChange(t *testing.T) {
	e, do := newStructEnv(t)
	setRiskState(t, e.app, e.m.StudentID, "HIGH")
	raw := do("GET", "/dean/settings", "")
	got := decodeJSON[settingsBody](t, raw)
	if w := do("PUT", "/dean/settings/risk", `{"value":`+string(got.Settings["risk"])+`}`); w.Code != 200 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "RISK_CHANGED"); n != 1 {
		t.Errorf("student %d", n)
	}
	if n := countNotices(t, e.app, e.m.AdvisorID, "RISK_CHANGED"); n != 1 {
		t.Errorf("advisor %d", n)
	}
	// the grade scale goes through the same hook
	scaleBody, _ := json.Marshal(map[string]any{"items": got.GradeScale})
	setRiskState(t, e.app, e.m.StudentID, "HIGH")
	if w := do("PUT", "/dean/grade-scale", string(scaleBody)); w.Code != 200 {
		t.Fatalf("scale: %d %s", w.Code, w.Body)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "RISK_CHANGED"); n != 2 {
		t.Errorf("after the scale %d", n)
	}
}

func TestTheFirstComputationIsSilent(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	q := store.New(e.app.DB)
	nf := service.NewNotifier(q, service.NewPerformance(q))
	nf.RiskCheck(t.Context(), []string{e.student})
	var states int
	if err := e.app.DB.QueryRow(t.Context(), "select count(*) from student_risk_state where student_id = $1", e.student).Scan(&states); err != nil || states != 1 {
		t.Fatalf("state rows %d %v", states, err)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 0 {
		t.Errorf("the first computation announced %d", n)
	}
	// a nil notifier is allowed everywhere
	var none *service.Notifier
	none.RiskCheck(t.Context(), []string{e.student})
	none.RiskBaselineAll(t.Context())
	none.AchievementReviewed(t.Context(), e.student, "x", "t", "APPROVED")
}

func TestTheBaselineLetsTheFirstWriteOfANewStudentBeAnnounced(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	path := "/api/v1/teacher/offerings/" + e.offering + "/grades"
	// nothing is remembered yet: the baseline takes the level before the write, the check compares after it
	if w := e.do("PUT", path, gradeItems(cell(e.student, "RK1", "0"), cell(e.student, "RK2", "0"), cell(e.student, "EXAM", "0")), auth.RoleTeacher); w.Code != 200 {
		t.Fatalf("grades: %d %s", w.Code, w.Body)
	}
	var states int
	if err := e.app.DB.QueryRow(t.Context(), "select count(*) from student_risk_state where student_id = $1", e.student).Scan(&states); err != nil || states != 1 {
		t.Fatalf("state rows %d %v", states, err)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Errorf("the first write was not announced: %d", n)
	}
}

func TestAMethodOnlyChangeIsSilent(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	q := store.New(e.app.DB)
	nf := service.NewNotifier(q, service.NewPerformance(q))
	nf.RiskCheck(t.Context(), []string{e.student}) // remembers level and method
	if _, err := e.app.DB.Exec(t.Context(), "update student_risk_state set method = 'OTHER' where student_id = $1", e.student); err != nil {
		t.Fatal(err)
	}
	nf.RiskCheck(t.Context(), []string{e.student})
	var method string
	if err := e.app.DB.QueryRow(t.Context(), "select method from student_risk_state where student_id = $1", e.student).Scan(&method); err != nil || method == "OTHER" {
		t.Errorf("method %q %v", method, err)
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 0 {
		t.Errorf("announced %d", n)
	}
}

func TestAStudentWhoseGroupHasNoAdvisorIsStillTold(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	if _, err := e.app.DB.Exec(t.Context(), "update groups set advisor_id = null where id = $1", e.m.GroupID); err != nil {
		t.Fatal(err)
	}
	setRiskState(t, e.app, e.student, "HIGH")
	e.do("PUT", "/api/v1/teacher/offerings/"+e.offering+"/grades", gradeItems(cell(e.student, "RK1", "100"), cell(e.student, "RK2", "100"), cell(e.student, "EXAM", "100")), auth.RoleTeacher)
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Errorf("student %d", n)
	}
	var total int
	if err := e.app.DB.QueryRow(t.Context(), "select count(*) from notifications").Scan(&total); err != nil || total != 1 {
		t.Errorf("rows %d %v", total, err)
	}
}

func TestAnInactiveStudentIsRememberedButNotAnnounced(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	setRiskState(t, e.app, e.student, "HIGH")
	if _, err := e.app.DB.Exec(t.Context(), "update users set is_active = false where id = $1", e.student); err != nil {
		t.Fatal(err)
	}
	q := store.New(e.app.DB)
	service.NewNotifier(q, service.NewPerformance(q)).RiskCheck(t.Context(), []string{e.student})
	var level string
	_ = e.app.DB.QueryRow(t.Context(), "select level from student_risk_state where student_id = $1", e.student).Scan(&level)
	if level == "HIGH" {
		t.Error("the level was not moved")
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED") + countNotices(t, e.app, e.m.AdvisorID, "RISK_CHANGED"); n != 0 {
		t.Errorf("announced %d", n)
	}
}

func TestConcurrentChecksAnnounceAChangeOnce(t *testing.T) {
	e := newTeacherEnv(t)
	e.app.Truncate(t, "notifications", "student_risk_state")
	setRiskState(t, e.app, e.student, "HIGH")
	q := store.New(e.app.DB)
	nf := service.NewNotifier(q, service.NewPerformance(q))
	done := make(chan struct{})
	for i := 0; i < 6; i++ {
		go func() {
			nf.RiskCheck(t.Context(), []string{e.student})
			done <- struct{}{}
		}()
	}
	for i := 0; i < 6; i++ {
		<-done
	}
	if n := countNotices(t, e.app, e.student, "RISK_CHANGED"); n != 1 {
		t.Errorf("student was told %d times", n)
	}
	if n := countNotices(t, e.app, e.m.AdvisorID, "RISK_CHANGED"); n != 1 {
		t.Errorf("advisor was told %d times", n)
	}
}

func TestRefusedReviewsAndSettingsWriteNoNotice(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	// another group's advisor does not see the achievement: 404, nothing written
	if code, _ := e.do(t, "POST", "/api/v1/achievements/"+a.ID+"/review", `{"decision":"APPROVE"}`, e.foreignAdvisor); code != 404 {
		t.Fatalf("foreign advisor: %d", code)
	}
	// a rejection without a comment is a validation error
	if code, _ := e.review(t, a.ID, `{"decision":"REJECT"}`); code != 422 {
		t.Fatalf("no comment: %d", code)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "ACHIEVEMENT_REVIEWED"); n != 0 {
		t.Errorf("notices %d", n)
	}
	// an invalid setting writes no risk notice either
	setRiskState(t, e.app, e.m.StudentID, "HIGH")
	if code, _ := e.do(t, "PUT", "/api/v1/dean/settings/score_weights", `{"value":{"rk1":0.9,"rk2":0.9,"exam":0.9}}`, e.dean); code != 422 {
		t.Fatalf("bad weights: %d", code)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "RISK_CHANGED"); n != 0 {
		t.Errorf("risk notices %d", n)
	}
}

func TestSettingsThatDoNotMoveRiskAreNotRecomputed(t *testing.T) {
	e, do := newStructEnv(t)
	setRiskState(t, e.app, e.m.StudentID, "HIGH")
	got := decodeJSON[settingsBody](t, do("GET", "/dean/settings", ""))
	if w := do("PUT", "/dean/settings/rating", `{"value":`+string(got.Settings["rating"])+`}`); w.Code != 200 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if n := countNotices(t, e.app, e.m.StudentID, "RISK_CHANGED"); n != 0 {
		t.Errorf("the rating setting announced %d", n)
	}
}
