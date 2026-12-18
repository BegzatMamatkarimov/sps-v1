package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"sps/internal/auth"
	"sps/internal/service"
	"sps/internal/store"
	"sps/internal/testutil"
)

// achEnv is a minimal dataset with a second student in the same group and a second group with its own
// advisor, so that ownership and group rules can be checked.
type achEnv struct {
	app            *testutil.App
	router         http.Handler
	m              testutil.Minimal
	student        *http.Cookie // student@demo.kz, group IS-23-1
	other          *http.Cookie // another student of the same group
	otherID        string
	advisor        *http.Cookie // advisor of IS-23-1
	foreignAdvisor *http.Cookie // advisor of another group
	dean           *http.Cookie
	teacher        *http.Cookie
	uploadDir      string
}

func newAchEnv(t *testing.T) *achEnv {
	t.Helper()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	ctx := context.Background()
	hash, _ := auth.HashPassword("x")
	scan := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := app.DB.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var otherID, foreignAdvisorID, group2 string
	scan(&otherID, `insert into users (email, password_hash, full_name, role) values ('other@demo.kz', $1, 'Other Student', 'STUDENT') returning id`, hash)
	if _, err := app.DB.Exec(ctx, `insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, 'S-002', 2023)`, otherID, m.GroupID); err != nil {
		t.Fatal(err)
	}
	scan(&foreignAdvisorID, `insert into users (email, password_hash, full_name, role) values ('advisor2@demo.kz', $1, 'Advisor Two', 'ADVISOR') returning id`, hash)
	scan(&group2, `insert into groups (name, faculty_id, course, advisor_id) values ('IS-23-2', $1, 2, $2) returning id`, m.FacultyID, foreignAdvisorID)
	_ = group2
	dir := t.TempDir()
	return &achEnv{
		app: app, m: m, uploadDir: dir, router: NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, UploadDir: dir}),
		student: testutil.LoginAs(t, m, auth.RoleStudent), other: testutil.CookieFor(t, app, "other@demo.kz"), otherID: otherID,
		advisor: testutil.LoginAs(t, m, auth.RoleAdvisor), foreignAdvisor: testutil.CookieFor(t, app, "advisor2@demo.kz"),
		dean: testutil.LoginAs(t, m, auth.RoleDean), teacher: testutil.LoginAs(t, m, auth.RoleTeacher),
	}
}

func (e *achEnv) do(t *testing.T, method, path, body string, c *http.Cookie) (int, []byte) {
	t.Helper()
	var cookies []*http.Cookie
	if c != nil {
		cookies = append(cookies, c) // nil means anonymous
	}
	w := testutil.DoJSON(t, e.router, method, path, body, cookies...)
	return w.Code, w.Body.Bytes()
}

func today() string { return time.Now().UTC().Format("2006-01-02") }

const hackathonBlock = `"hackathon":{"teamName":"Byte Steppe","teamMembers":["Anna","Boris"],"projectName":"SmartCampus","githubUrl":"https://github.com/byte-steppe/smartcampus","demoUrl":"https://demo.example.com"}`

func body(typ, level string, extra string) string {
	b := `{"type":"` + typ + `","title":"Title of ` + typ + `","date":"` + today() + `","level":"` + level + `"`
	if extra != "" {
		b += "," + extra
	}
	return b + "}"
}

func decode(t *testing.T, raw []byte) service.AchievementDTO {
	t.Helper()
	var a service.AchievementDTO
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatalf("body %s: %v", raw, err)
	}
	return a
}

func (e *achEnv) create(t *testing.T, c *http.Cookie, b string) service.AchievementDTO {
	t.Helper()
	code, raw := e.do(t, "POST", "/api/v1/achievements", b, c)
	if code != 201 {
		t.Fatalf("create: %d %s", code, raw)
	}
	return decode(t, raw)
}

func (e *achEnv) setStatus(t *testing.T, id, status string) {
	t.Helper()
	if _, err := e.app.DB.Exec(context.Background(),
		`update achievements set status = $2::achievement_status, points = case when $2 = 'APPROVED' then 20 else 0 end,
		 reviewed_by = $3, reviewed_at = now(), review_comment = case when $2 = 'REJECTED' then 'No proof' else null end where id = $1`,
		id, status, e.m.AdvisorID); err != nil {
		t.Fatal(err)
	}
}

func TestCreateEveryType(t *testing.T) {
	e := newAchEnv(t)
	for _, typ := range []string{"OLYMPIAD", "CERTIFICATE", "PUBLICATION", "SPORT"} {
		a := e.create(t, e.student, body(typ, "FINALIST", `"description":"Details"`))
		if a.Type != typ || a.Status != "PENDING" || a.Points != 0 || a.StudentID != e.m.StudentID || a.Hackathon != nil {
			t.Errorf("%s: %+v", typ, a)
		}
		if a.Description == nil || *a.Description != "Details" || a.Date != today() {
			t.Errorf("%s: description/date %+v", typ, a)
		}
	}
	h := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	if h.Hackathon == nil || h.Hackathon.TeamName != "Byte Steppe" || len(h.Hackathon.TeamMembers) != 2 ||
		h.Hackathon.ProjectName != "SmartCampus" || h.Hackathon.GithubURL == nil || *h.Hackathon.GithubURL != "https://github.com/byte-steppe/smartcampus" {
		t.Errorf("hackathon: %+v", h.Hackathon)
	}
}

func TestCreateValidation(t *testing.T) {
	e := newAchEnv(t)
	cases := []struct {
		name  string
		body  string
		field string
		code  string
	}{
		{"hackathon without details", body("HACKATHON", "WINNER", ""), "hackathon", "required"},
		{"details on another type", body("SPORT", "WINNER", hackathonBlock), "hackathon", "invalid"},
		{"future date", `{"type":"SPORT","title":"T","date":"2999-01-01","level":"WINNER"}`, "date", "out_of_range"},
		{"bad date format", `{"type":"SPORT","title":"T","date":"01.02.2025","level":"WINNER"}`, "date", "invalid"},
		{"missing title", `{"type":"SPORT","date":"2025-01-01","level":"WINNER"}`, "title", "required"},
		{"title too long", `{"type":"SPORT","title":"` + strings.Repeat("x", 121) + `","date":"2025-01-01","level":"WINNER"}`, "title", "too_long"},
		{"unknown type", `{"type":"CHESS","title":"T","date":"2025-01-01","level":"WINNER"}`, "type", "invalid"},
		{"unknown level", `{"type":"SPORT","title":"T","date":"2025-01-01","level":"GOD"}`, "level", "invalid"},
		{"description too long", body("SPORT", "WINNER", `"description":"`+strings.Repeat("x", 1001)+`"`), "description", "too_long"},
		{"team name required", body("HACKATHON", "WINNER", `"hackathon":{"teamMembers":["A"],"projectName":"P"}`), "hackathon.teamName", "required"},
		{"at least one member", body("HACKATHON", "WINNER", `"hackathon":{"teamName":"T","teamMembers":[],"projectName":"P"}`), "hackathon.teamMembers", "out_of_range"},
		{"project name required", body("HACKATHON", "WINNER", `"hackathon":{"teamName":"T","teamMembers":["A"]}`), "hackathon.projectName", "required"},
		{"github must be github.com", body("HACKATHON", "WINNER", `"hackathon":{"teamName":"T","teamMembers":["A"],"projectName":"P","githubUrl":"https://gitlab.com/x/y"}`), "hackathon.githubUrl", "invalid"},
		{"demo must be https", body("HACKATHON", "WINNER", `"hackathon":{"teamName":"T","teamMembers":["A"],"projectName":"P","demoUrl":"http://demo.example.com"}`), "hackathon.demoUrl", "invalid"},
		{"unknown event", body("OLYMPIAD", "WINNER", `"eventId":"`+noSuchID+`"`), "eventId", "invalid"},
		{"unknown file", body("OLYMPIAD", "WINNER", `"fileId":"`+noSuchID+`"`), "fileId", "invalid"},
	}
	for _, c := range cases {
		code, raw := e.do(t, "POST", "/api/v1/achievements", c.body, e.student)
		var b errBody
		_ = json.Unmarshal(raw, &b)
		if code != 422 || b.Error.Fields[c.field] != c.code {
			t.Errorf("%s: %d %s (want %s=%s)", c.name, code, raw, c.field, c.code)
		}
	}
	// nothing was stored by the failed requests
	var n int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from achievements").Scan(&n)
	if n != 0 {
		t.Errorf("%d achievements stored by invalid requests", n)
	}
}

func TestAnotherStudentsFileCannotBeAttached(t *testing.T) {
	e := newAchEnv(t)
	var fileID string
	if err := e.app.DB.QueryRow(context.Background(),
		`insert into files (owner_id, original_name, mime, size_bytes, storage_path) values ($1, 'x.pdf', 'application/pdf', 10, 'x') returning id`, e.otherID).Scan(&fileID); err != nil {
		t.Fatal(err)
	}
	code, raw := e.do(t, "POST", "/api/v1/achievements", body("SPORT", "WINNER", `"fileId":"`+fileID+`"`), e.student)
	if code != 422 {
		t.Fatalf("%d %s", code, raw)
	}
	// the owner can attach it
	a := e.create(t, e.other, body("SPORT", "WINNER", `"fileId":"`+fileID+`"`))
	if a.File == nil || a.File.ID != fileID || a.File.Name != "x.pdf" || a.File.URL != "/api/v1/uploads/"+fileID {
		t.Errorf("file: %+v", a.File)
	}
}

func TestListOwnNewestFirstWithFilters(t *testing.T) {
	e := newAchEnv(t)
	old := e.create(t, e.student, `{"type":"SPORT","title":"Old","date":"2024-01-01","level":"PARTICIPANT"}`)
	e.create(t, e.student, `{"type":"CERTIFICATE","title":"New","date":"2025-06-01","level":"PRIZE"}`)
	e.create(t, e.other, body("SPORT", "WINNER", "")) // somebody else's
	e.setStatus(t, old.ID, "APPROVED")

	var all struct {
		Items []service.AchievementDTO `json:"items"`
		Total int                      `json:"total"`
	}
	_, raw := e.do(t, "GET", "/api/v1/achievements", "", e.student)
	_ = json.Unmarshal(raw, &all)
	if all.Total != 2 || len(all.Items) != 2 || all.Items[0].Title != "New" || all.Items[1].Title != "Old" {
		t.Fatalf("list: %s", raw)
	}
	for path, want := range map[string]int{
		"/api/v1/achievements?status=APPROVED": 1, "/api/v1/achievements?status=PENDING": 1, "/api/v1/achievements?status=REJECTED": 0,
		"/api/v1/achievements?type=SPORT": 1, "/api/v1/achievements?type=SPORT&status=PENDING": 0,
	} {
		_, raw := e.do(t, "GET", path, "", e.student)
		var l struct{ Items []service.AchievementDTO }
		_ = json.Unmarshal(raw, &l)
		if len(l.Items) != want {
			t.Errorf("%s: %d items, want %d", path, len(l.Items), want)
		}
	}
	if code, _ := e.do(t, "GET", "/api/v1/achievements?status=BOGUS", "", e.student); code != 422 {
		t.Errorf("invalid status: %d", code)
	}
}

func TestPatchRules(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "PARTICIPANT", ""))

	// pending: edited in place
	code, raw := e.do(t, "PATCH", "/api/v1/achievements/"+a.ID, body("OLYMPIAD", "WINNER", `"description":"changed"`), e.student)
	if got := decode(t, raw); code != 200 || got.Type != "OLYMPIAD" || got.Level != "WINNER" || got.Status != "PENDING" || got.Description == nil {
		t.Fatalf("patch pending: %d %s", code, raw)
	}
	// into a hackathon and back: the block is created and removed
	code, raw = e.do(t, "PATCH", "/api/v1/achievements/"+a.ID, body("HACKATHON", "WINNER", hackathonBlock), e.student)
	if got := decode(t, raw); code != 200 || got.Hackathon == nil {
		t.Fatalf("to hackathon: %d %s", code, raw)
	}
	code, raw = e.do(t, "PATCH", "/api/v1/achievements/"+a.ID, body("SPORT", "WINNER", ""), e.student)
	if got := decode(t, raw); code != 200 || got.Hackathon != nil {
		t.Fatalf("back to sport: %d %s", code, raw)
	}
	var details int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from hackathon_details").Scan(&details)
	if details != 0 {
		t.Errorf("%d hackathon rows left", details)
	}

	// rejected: goes back to pending, review fields are cleared
	e.setStatus(t, a.ID, "REJECTED")
	code, raw = e.do(t, "PATCH", "/api/v1/achievements/"+a.ID, body("SPORT", "FINALIST", ""), e.student)
	got := decode(t, raw)
	if code != 200 || got.Status != "PENDING" || got.ReviewComment != nil || got.ReviewedAt != nil || got.ReviewerName != nil || got.Points != 0 {
		t.Fatalf("patch rejected: %d %s", code, raw)
	}

	// approved: 409, nothing changes
	e.setStatus(t, a.ID, "APPROVED")
	if code, raw := e.do(t, "PATCH", "/api/v1/achievements/"+a.ID, body("SPORT", "PARTICIPANT", ""), e.student); code != 409 {
		t.Fatalf("patch approved: %d %s", code, raw)
	}
	var level, status string
	_ = e.app.DB.QueryRow(context.Background(), "select level::text, status::text from achievements where id = $1", a.ID).Scan(&level, &status)
	if level != "FINALIST" || status != "APPROVED" {
		t.Errorf("approved row changed: %s %s", level, status)
	}
	// an invalid body on an editable row is a 422, not a change
	b := e.create(t, e.student, body("SPORT", "PARTICIPANT", ""))
	if code, _ := e.do(t, "PATCH", "/api/v1/achievements/"+b.ID, `{"type":"HACKATHON","title":"T","date":"2025-01-01","level":"WINNER"}`, e.student); code != 422 {
		t.Errorf("invalid patch: %d", code)
	}
}

func TestDeleteRules(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("HACKATHON", "WINNER", hackathonBlock))
	if code, _ := e.do(t, "DELETE", "/api/v1/achievements/"+a.ID, "", e.student); code != 204 {
		t.Fatalf("delete pending: %d", code)
	}
	if code, _ := e.do(t, "GET", "/api/v1/achievements/"+a.ID, "", e.student); code != 404 {
		t.Errorf("deleted: %d", code)
	}
	var details int
	_ = e.app.DB.QueryRow(context.Background(), "select count(*) from hackathon_details").Scan(&details)
	if details != 0 {
		t.Errorf("details were not deleted with the achievement: %d", details)
	}
	r := e.create(t, e.student, body("SPORT", "WINNER", ""))
	e.setStatus(t, r.ID, "REJECTED")
	if code, _ := e.do(t, "DELETE", "/api/v1/achievements/"+r.ID, "", e.student); code != 204 {
		t.Errorf("delete rejected: %d", code)
	}
	p := e.create(t, e.student, body("SPORT", "WINNER", ""))
	e.setStatus(t, p.ID, "APPROVED")
	if code, _ := e.do(t, "DELETE", "/api/v1/achievements/"+p.ID, "", e.student); code != 409 {
		t.Errorf("delete approved: %d", code)
	}
}

func TestOwnershipAndGroupAccess(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	path := "/api/v1/achievements/" + a.ID

	// another student: 404 for read, patch and delete (not 403: the id must not be confirmed)
	for method, b := range map[string]string{"GET": "", "PATCH": body("SPORT", "PARTICIPANT", ""), "DELETE": ""} {
		if code, _ := e.do(t, method, path, b, e.other); code != 404 {
			t.Errorf("%s by another student: %d", method, code)
		}
	}
	// the advisor of the group and the dean can read; the advisor of another group gets 404
	if code, raw := e.do(t, "GET", path, "", e.advisor); code != 200 || decode(t, raw).StudentName != "Student Demo" {
		t.Errorf("advisor of the group: %d %s", code, raw)
	}
	if code, _ := e.do(t, "GET", path, "", e.dean); code != 200 {
		t.Errorf("dean: %d", code)
	}
	if code, _ := e.do(t, "GET", path, "", e.foreignAdvisor); code != 404 {
		t.Errorf("advisor of another group: %d", code)
	}
	if code, _ := e.do(t, "GET", path, "", e.teacher); code != 403 {
		t.Errorf("teacher: %d", code)
	}
	// advisors and the dean do not edit
	for _, c := range []*http.Cookie{e.advisor, e.dean} {
		if code, _ := e.do(t, "PATCH", path, body("SPORT", "PARTICIPANT", ""), c); code != 403 {
			t.Errorf("edit by staff: %d", code)
		}
	}
	// a malformed id is a plain 404
	if code, _ := e.do(t, "GET", "/api/v1/achievements/not-a-uuid", "", e.student); code != 404 {
		t.Errorf("malformed id: %d", code)
	}
}

// The guarded queries are the last line of defence when an approval lands between a check and a write.
func TestGuardedWritesRefuseAnApprovedAchievement(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	e.setStatus(t, a.ID, "APPROVED")
	ctx := context.Background()
	q := store.New(e.app.DB)

	var date pgtype.Date
	_ = date.Scan(time.Now())
	n, err := q.UpdateAchievement(ctx, store.UpdateAchievementParams{
		ID: a.ID, Type: store.AchievementTypeSPORT, Title: "Changed behind the advisor's back", Date: date, Level: store.AchievementLevelPARTICIPANT,
	})
	if err != nil || n != 0 {
		t.Errorf("update of an approved row: %d rows, %v", n, err)
	}
	if n, err := q.DeleteAchievement(ctx, a.ID); err != nil || n != 0 {
		t.Errorf("delete of an approved row: %d rows, %v", n, err)
	}
	var title, status string
	_ = e.app.DB.QueryRow(ctx, "select title, status::text from achievements where id = $1", a.ID).Scan(&title, &status)
	if status != "APPROVED" || title == "Changed behind the advisor's back" {
		t.Errorf("the approved row changed: %s %s", title, status)
	}
}

func TestReviewIsRefusedWhenTheStudentChangedTheLevelMeanwhile(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "PARTICIPANT", ""))
	q := store.New(e.app.DB)
	// the advisor read PARTICIPANT (5 points); the student edited it to WINNER before the decision was saved
	if _, err := e.app.DB.Exec(context.Background(), `update achievements set level = 'WINNER' where id = $1`, a.ID); err != nil {
		t.Fatal(err)
	}
	by := e.m.AdvisorID
	n, err := q.ReviewAchievement(context.Background(), store.ReviewAchievementParams{
		ID: a.ID, Status: store.AchievementStatusAPPROVED, Level: store.AchievementLevelPARTICIPANT, Points: 5, ReviewedBy: &by,
		ExpectedType: store.AchievementTypeSPORT, ExpectedLevel: store.AchievementLevelPARTICIPANT,
	})
	if err != nil || n != 0 {
		t.Fatalf("a decision for content that changed must not apply: %d rows, %v", n, err)
	}
}

func TestPatchOfAnApprovedAchievementAfterTheCheckIsAConflict(t *testing.T) {
	e := newAchEnv(t)
	a := e.create(t, e.student, body("SPORT", "WINNER", ""))
	e.setStatus(t, a.ID, "APPROVED")
	if code, _ := e.do(t, "DELETE", "/api/v1/achievements/"+a.ID, "", e.student); code != 409 {
		t.Errorf("delete: %d", code)
	}
}
