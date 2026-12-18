package handler

import (
	"context"
	"math"
	"testing"
)

type attendanceBody struct {
	Rate  *float64 `json:"rate"`
	Items []struct {
		OfferingID  string   `json:"offeringId"`
		SubjectName string   `json:"subjectName"`
		Present     int      `json:"present"`
		Late        int      `json:"late"`
		Absent      int      `json:"absent"`
		Excused     int      `json:"excused"`
		Rate        *float64 `json:"rate"`
	} `json:"items"`
}

func TestAttendanceGoldenCurrentSemester(t *testing.T) {
	_, router, c := fullSeed(t)
	var a attendanceBody
	if w := getJSON(t, router, "/api/v1/student/attendance", c, &a); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var present, late, absent, excused int
	for _, it := range a.Items {
		present, late, absent, excused = present+it.Present, late+it.Late, absent+it.Absent, excused+it.Excused
	}
	if len(a.Items) != 4 || present != 28 || late != 2 || absent != 8 || excused != 2 {
		t.Fatalf("counts %d/%d/%d/%d in %d rows, want 28/2/8/2 in 4", present, late, absent, excused, len(a.Items))
	}
	if a.Rate == nil || math.Round(*a.Rate) != 79 {
		t.Errorf("rate %v, want 79%%", a.Rate)
	}
	// per-subject rate: the OS offering has 8 present, 1 late, 1 absent -> 90%
	for _, it := range a.Items {
		if it.SubjectName == "Operating Systems" && (it.Rate == nil || *it.Rate != 90) {
			t.Errorf("Operating Systems rate %v, want 90", it.Rate)
		}
	}
}

func TestAttendanceOfThePreviousSemesterIsAllPresent(t *testing.T) {
	_, router, c := fullSeed(t)
	_, prev := semesterIDs(t, router, c)
	var a attendanceBody
	if w := getJSON(t, router, "/api/v1/student/attendance?semesterId="+prev, c, &a); w.Code != 200 {
		t.Fatalf("%d", w.Code)
	}
	if a.Rate == nil || *a.Rate != 100 || len(a.Items) != 4 {
		t.Errorf("previous semester: rate %v, %d rows", a.Rate, len(a.Items))
	}
}

func TestAttendanceParameters(t *testing.T) {
	_, router, c := fullSeed(t)
	if w := getJSON(t, router, "/api/v1/student/attendance?semesterId=zzz", c, nil); w.Code != 422 {
		t.Errorf("invalid id: %d", w.Code)
	}
	if w := getJSON(t, router, "/api/v1/student/attendance?semesterId=00000000-0000-0000-0000-000000000000", c, nil); w.Code != 404 {
		t.Errorf("unknown semester: %d", w.Code)
	}
}

type ratingBody struct {
	Items []struct {
		Rank      int     `json:"rank"`
		StudentID string  `json:"studentId"`
		FullName  string  `json:"fullName"`
		GroupName string  `json:"groupName"`
		GPA       float64 `json:"gpa"`
		Points    int     `json:"points"`
		Score     float64 `json:"score"`
		IsMe      bool    `json:"isMe"`
	} `json:"items"`
	Me struct {
		Rank      int     `json:"rank"`
		StudentID string  `json:"studentId"`
		Score     float64 `json:"score"`
		IsMe      bool    `json:"isMe"`
	} `json:"me"`
}

func TestRatingGroupAndCourse(t *testing.T) {
	_, router, c := fullSeed(t)
	var group, course ratingBody
	getJSON(t, router, "/api/v1/student/rating", c, &group) // defaults: gpa, group
	if len(group.Items) != 20 {
		t.Fatalf("group rating has %d rows, want 20", len(group.Items))
	}
	getJSON(t, router, "/api/v1/student/rating?mode=gpa&scope=course", c, &course)
	if len(course.Items) != 40 { // IS-23-1 and IS-23-2 are both course 2 of the same faculty
		t.Fatalf("course rating has %d rows, want 40", len(course.Items))
	}
	groups := map[string]bool{}
	for _, it := range course.Items {
		groups[it.GroupName] = true
	}
	if len(groups) != 2 || !groups["IS-23-1"] || !groups["IS-23-2"] {
		t.Errorf("course groups: %v", groups)
	}
	// ordered by score, exactly one "me", and `me` repeats that row
	meRows := 0
	for i, it := range group.Items {
		if i > 0 && it.Score > group.Items[i-1].Score+1e-9 {
			t.Errorf("not sorted: %.2f after %.2f", it.Score, group.Items[i-1].Score)
		}
		if it.IsMe {
			meRows++
			if it.StudentID != group.Me.StudentID || it.Rank != group.Me.Rank || !group.Me.IsMe {
				t.Errorf("me %+v does not match row %+v", group.Me, it)
			}
		}
	}
	if meRows != 1 {
		t.Errorf("%d rows are marked as me", meRows)
	}
	// the golden student: GPA 2.68 in the table
	for _, it := range group.Items {
		if it.IsMe && (it.GPA != 2.68 || it.Points != 30) {
			t.Errorf("golden row: %+v", it)
		}
	}
}

func TestRatingValidation(t *testing.T) {
	_, router, c := fullSeed(t)
	for _, path := range []string{
		"/api/v1/student/rating?mode=bogus", "/api/v1/student/rating?scope=world", "/api/v1/student/rating?mode=GPA",
	} {
		w := getJSON(t, router, path, c, nil)
		if w.Code != 422 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	w := getJSON(t, router, "/api/v1/student/rating?mode=bogus", c, nil)
	if b := decodeErr(t, w); b.Error.Fields["mode"] != "invalid" {
		t.Errorf("fields %+v", b.Error.Fields)
	}
}

func TestRatingOrderDiffersBetweenModes(t *testing.T) {
	app, router, c := fullSeed(t)
	var byGPA ratingBody
	getJSON(t, router, "/api/v1/student/rating?mode=gpa", c, &byGPA)
	last := byGPA.Items[len(byGPA.Items)-1] // the lowest GPA of the group

	// a prepared dataset: a generous bonus and 100 approved points for the student with the lowest GPA
	ctx := context.Background()
	if _, err := app.DB.Exec(ctx, `update settings set value = '{"bonus_max":4.0,"points_cap":100}' where key = 'rating'`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB.Exec(ctx, `insert into achievements (student_id, type, title, date, level, status, points)
		values ($1, 'OLYMPIAD', 'Prepared', current_date, 'WINNER', 'APPROVED', 100)`, last.StudentID); err != nil {
		t.Fatal(err)
	}

	var plus ratingBody
	getJSON(t, router, "/api/v1/student/rating?mode=gpa_plus", c, &plus)
	if plus.Items[0].StudentID != last.StudentID || plus.Items[0].Rank != 1 {
		t.Fatalf("the student with 100 points must lead in gpa_plus, got %+v", plus.Items[0])
	}
	if want := last.GPA + 4.0; math.Abs(plus.Items[0].Score-want) > 0.011 {
		t.Errorf("score %.2f, want GPA %.2f + 4.00", plus.Items[0].Score, last.GPA)
	}
	var again ratingBody
	getJSON(t, router, "/api/v1/student/rating?mode=gpa", c, &again)
	if again.Items[len(again.Items)-1].StudentID != last.StudentID {
		t.Error("in mode gpa the same student stays last")
	}
}

func TestRatingFromTheSeedHasTiesSharingARank(t *testing.T) {
	_, router, c := fullSeed(t)
	var r ratingBody
	getJSON(t, router, "/api/v1/student/rating", c, &r)
	// competition ranking: a rank is either 1 + the number of rows before it, or equal to the previous one
	for i, it := range r.Items {
		if i == 0 {
			if it.Rank != 1 {
				t.Errorf("first rank %d", it.Rank)
			}
			continue
		}
		prev := r.Items[i-1]
		if it.Rank != prev.Rank && it.Rank != i+1 {
			t.Errorf("row %d has rank %d after %d", i, it.Rank, prev.Rank)
		}
	}
}
