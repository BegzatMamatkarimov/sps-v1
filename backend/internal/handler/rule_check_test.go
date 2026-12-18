package handler

import (
	"context"
	"encoding/json"
	"testing"
)

// The core rule of the order (S4-11): student B is below student A by GPA; B submits a hackathon win;
// the advisor approves it; the rating in mode gpa_plus now ranks B above A, mode gpa is unchanged, and
// the points show up in B's summary.
func TestApprovedAchievementChangesTheRatingOfModeGpaPlusOnly(t *testing.T) {
	e := newAchEnv(t)
	ctx := context.Background()

	// one completed semester with two subjects (4 and 1 credits) in the group of both students
	var semID, algID, dbID, algOff, dbOff string
	scan := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := e.app.DB.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	scan(&semID, `insert into semesters (name, start_date, end_date, is_current) values ('Done', '2025-02-01', '2025-06-01', false) returning id`)
	scan(&algID, `insert into subjects (code, name, credits) values ('ALG', 'Algorithms', 4) returning id`)
	scan(&dbID, `insert into subjects (code, name, credits) values ('DB', 'Databases', 1) returning id`)
	scan(&algOff, `insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id`, algID, e.m.GroupID, e.m.TeacherID, semID)
	scan(&dbOff, `insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id`, dbID, e.m.GroupID, e.m.TeacherID, semID)
	grade := func(student, offering string, score int) {
		t.Helper()
		for _, kind := range []string{"RK1", "RK2", "EXAM"} {
			if _, err := e.app.DB.Exec(ctx, `insert into grades (student_id, offering_id, kind, score) values ($1, $2, $3::grade_kind, $4)`, student, offering, kind, score); err != nil {
				t.Fatal(err)
			}
		}
	}
	// A: 85 (B+ 3.33) and 80 (B 3.00): GPA (3.33×4 + 3.00×1) / 5 = 3.26
	grade(e.m.StudentID, algOff, 85)
	grade(e.m.StudentID, dbOff, 80)
	// B: 85 (B+ 3.33) and 70 (C+ 2.33): GPA (3.33×4 + 2.33×1) / 5 = 3.13, below A by 0.13
	grade(e.otherID, algOff, 85)
	grade(e.otherID, dbOff, 70)

	type row struct {
		StudentID string  `json:"studentId"`
		Rank      int     `json:"rank"`
		GPA       float64 `json:"gpa"`
		Points    int     `json:"points"`
		Score     float64 `json:"score"`
	}
	order := func(mode string) []row {
		t.Helper()
		code, raw := e.do(t, "GET", "/api/v1/student/rating?mode="+mode, "", e.student)
		if code != 200 {
			t.Fatalf("rating %s: %d %s", mode, code, raw)
		}
		var r struct{ Items []row }
		_ = json.Unmarshal(raw, &r)
		return r.Items
	}
	first := func(rows []row) string { return rows[0].StudentID }

	// before: A leads in both modes
	for _, mode := range []string{"gpa", "gpa_plus"} {
		rows := order(mode)
		if len(rows) != 2 || first(rows) != e.m.StudentID || rows[0].GPA != 3.26 || rows[1].GPA != 3.13 {
			t.Fatalf("before, %s: %+v", mode, rows)
		}
	}

	// B submits a hackathon win: pending points do not count
	h := e.create(t, e.other, body("HACKATHON", "WINNER", hackathonBlock))
	if h.Status != "PENDING" || h.Points != 0 {
		t.Fatalf("submitted: %+v", h)
	}
	if rows := order("gpa_plus"); first(rows) != e.m.StudentID || rows[1].Points != 0 {
		t.Fatalf("a pending achievement must not move the rating: %+v", rows)
	}
	var s summaryBody
	getJSON(t, e.router, "/api/v1/student/summary", e.other, &s)
	if s.Achievements.Pending != 1 || s.Achievements.Approved != 0 || s.Achievements.Points != 0 {
		t.Fatalf("summary of B before the review: %+v", s.Achievements)
	}

	// the advisor approves: 30 points from the table
	if code, raw := e.review(t, h.ID, `{"decision":"APPROVE"}`); code != 200 || decode(t, raw).Points != 30 {
		t.Fatalf("approve: %d %s", code, raw)
	}

	// after, gpa_plus: B = 3.13 + 1.0 × 30 / 100 = 3.43 beats A = 3.26
	rows := order("gpa_plus")
	if first(rows) != e.otherID || rows[0].Rank != 1 || rows[1].StudentID != e.m.StudentID || rows[1].Rank != 2 {
		t.Fatalf("after approval, gpa_plus: %+v", rows)
	}
	if rows[0].Points != 30 || rows[0].Score != 3.43 || rows[1].Score != 3.26 {
		t.Errorf("scores: %+v", rows)
	}
	// after, gpa: unchanged
	rows = order("gpa")
	if first(rows) != e.m.StudentID || rows[0].Rank != 1 || rows[1].Rank != 2 || rows[0].Score != 3.26 || rows[1].Score != 3.13 {
		t.Fatalf("after approval, gpa: %+v", rows)
	}

	// B's summary: points updated, rank per mode follows
	getJSON(t, e.router, "/api/v1/student/summary", e.other, &s)
	if s.Achievements.Approved != 1 || s.Achievements.Pending != 0 || s.Achievements.Points != 30 {
		t.Errorf("summary of B after the review: %+v", s.Achievements)
	}
	if s.Rank.GPA.Place != 2 || s.Rank.GPAPlus.Place != 1 {
		t.Errorf("B's places: gpa %d, gpa_plus %d, want 2 and 1", s.Rank.GPA.Place, s.Rank.GPAPlus.Place)
	}
	var a summaryBody
	getJSON(t, e.router, "/api/v1/student/summary", e.student, &a)
	if a.Rank.GPA.Place != 1 || a.Rank.GPAPlus.Place != 2 || a.Achievements.Points != 0 {
		t.Errorf("A: %+v %+v", a.Rank, a.Achievements)
	}

	// a rejection changes nothing: C submits, the advisor rejects, the rating stays
	c := e.create(t, e.student, body("OLYMPIAD", "WINNER", ""))
	if code, _ := e.review(t, c.ID, `{"decision":"REJECT","comment":"No proof"}`); code != 200 {
		t.Fatalf("reject: %d", code)
	}
	if rows := order("gpa_plus"); first(rows) != e.otherID || rows[1].Points != 0 {
		t.Errorf("a rejected achievement moved the rating: %+v", rows)
	}
}
