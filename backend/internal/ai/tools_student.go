package ai

import (
	"context"
	"encoding/json"
	"math"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/service"
)

// Services are the use-cases the tools call; the same ones the HTTP handlers use.
type Services struct {
	Performance  *service.Performance
	Achievements *service.Achievements
	Events       *service.Events
	Teacher      *service.Teacher
	Recommender  *service.Recommender
}

var (
	student        = []auth.Role{auth.RoleStudent}
	studentTeacher = []auth.Role{auth.RoleStudent, auth.RoleTeacher}
)

const noArgs = `{"type":"object","properties":{}}`

// studentTools are the tools of docs/ai-assistant.md#tools for the STUDENT role, plus list_events.
func studentTools(s Services) []Tool {
	return []Tool{
		{
			Name:        "get_my_performance",
			Description: "GPA, credits and, per subject, the grades (rk1, rk2, exam, total, letter) and attendance of the current student. Default is the current semester.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"semester":{"type":"string","enum":["current","all"],"description":"current (default) or all semesters"}}}`),
			Roles:       student,
			Run: func(ctx context.Context, a auth.Actor, args json.RawMessage) (any, error) {
				return myPerformance(ctx, s, a, args)
			},
		},
		{
			Name:        "get_my_rating",
			Description: "The student's place and the number of ranked students in both rating modes (gpa, gpa_plus) within the group or the course, and the score gap to the next place.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"scope":{"type":"string","enum":["group","course"],"description":"group (default) or course"}}}`),
			Roles:       student,
			Run: func(ctx context.Context, a auth.Actor, args json.RawMessage) (any, error) {
				return myRating(ctx, s, a, args)
			},
		},
		{
			Name:        "get_my_risk",
			Description: "The student's academic risk level, score and reason codes (ATTENDANCE_WARNING, ATTENDANCE_CRITICAL, DEBT:<subject>, GPA_LOW, ...).",
			Schema:      json.RawMessage(noArgs),
			Roles:       student,
			Run:         func(ctx context.Context, a auth.Actor, _ json.RawMessage) (any, error) { return myRisk(ctx, s, a) },
		},
		{
			Name:        "get_my_achievements",
			Description: "The student's achievements with status and points, and the total of approved points.",
			Schema:      json.RawMessage(noArgs),
			Roles:       student,
			Run: func(ctx context.Context, a auth.Actor, _ json.RawMessage) (any, error) {
				return myAchievements(ctx, s, a)
			},
		},
		{
			Name:        "list_events",
			Description: "Events of the university catalog: title, type, dates, registration deadline, tags, link. Default is upcoming events.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"type":{"type":"string","enum":["HACKATHON","OLYMPIAD","CONFERENCE","OTHER"]},"when":{"type":"string","enum":["upcoming","past","all"]}}}`),
			Roles:       studentTeacher,
			Run: func(ctx context.Context, _ auth.Actor, args json.RawMessage) (any, error) {
				return listEvents(ctx, s, args)
			},
		},
		{
			Name:        "recommend_events",
			Description: "Upcoming events that fit the student: their tags meet the tags of the subjects the student is strong in. Each item has the matched tags and a score.",
			Schema:      json.RawMessage(noArgs),
			Roles:       student,
			Run: func(ctx context.Context, a auth.Actor, _ json.RawMessage) (any, error) {
				return recommendEvents(ctx, s, a)
			},
		},
	}
}

// ---- get_my_performance ----

type attendanceResult struct {
	Present int      `json:"present"`
	Late    int      `json:"late"`
	Absent  int      `json:"absent"`
	Excused int      `json:"excused"`
	Rate    *float64 `json:"ratePercent,omitempty"`
}

type subjectResult struct {
	Subject    string            `json:"subject"`
	Credits    int               `json:"credits"`
	RK1        *float64          `json:"rk1,omitempty"`
	RK2        *float64          `json:"rk2,omitempty"`
	Exam       *float64          `json:"exam,omitempty"`
	Total      *int              `json:"total,omitempty"`
	Letter     *string           `json:"letter,omitempty"`
	Attendance *attendanceResult `json:"attendance,omitempty"`
}

type semesterResult struct {
	Semester    string          `json:"semester"`
	Current     bool            `json:"current"`
	SemesterGPA *float64        `json:"semesterGpa,omitempty"`
	Subjects    []subjectResult `json:"subjects"`
}

type performanceResult struct {
	GPA                   *float64         `json:"gpa"`
	CurrentSemesterGPA    *float64         `json:"currentSemesterGpa,omitempty"`
	CreditsEarned         int              `json:"creditsEarned"`
	AttendancePercent     *float64         `json:"attendancePercent,omitempty"`
	Semesters             []semesterResult `json:"semesters"`
	SubjectsNotShownCount int              `json:"subjectsNotShown,omitempty"`
}

func myPerformance(ctx context.Context, s Services, a auth.Actor, args json.RawMessage) (any, error) {
	var in struct {
		Semester string `json:"semester"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := oneOf("semester", in.Semester, "current", "all"); err != nil {
		return nil, err
	}
	sum, err := s.Performance.Summary(ctx, a)
	if err != nil {
		return nil, err
	}
	out := performanceResult{GPA: sum.GPA, CurrentSemesterGPA: sum.SemesterGPA, CreditsEarned: sum.CreditsEarned, AttendancePercent: sum.AttendanceRate, Semesters: []semesterResult{}}
	sems, err := s.Performance.Semesters(ctx)
	if err != nil {
		return nil, err
	}
	shown := 0
	for _, sem := range sems { // newest first
		if in.Semester != "all" && !sem.IsCurrent {
			continue
		}
		grades, err := s.Performance.Grades(ctx, a, sem.ID)
		if err != nil {
			return nil, err
		}
		att, err := s.Performance.Attendance(ctx, a, sem.ID)
		if err != nil {
			return nil, err
		}
		byOffering := map[string]service.AttendanceRowDTO{}
		for _, r := range att.Items {
			byOffering[r.OfferingID] = r
		}
		res := semesterResult{Semester: sem.Name, Current: sem.IsCurrent, SemesterGPA: grades.SemesterGPA, Subjects: []subjectResult{}}
		for _, g := range grades.Items {
			if shown >= MaxListItems {
				out.SubjectsNotShownCount++
				continue
			}
			shown++
			sr := subjectResult{Subject: g.Subject.Name, Credits: g.Subject.Credits, RK1: g.RK1, RK2: g.RK2, Exam: g.Exam, Total: g.Total, Letter: g.Letter}
			if r, ok := byOffering[g.OfferingID]; ok {
				sr.Attendance = &attendanceResult{Present: r.Present, Late: r.Late, Absent: r.Absent, Excused: r.Excused, Rate: r.Rate}
			}
			res.Subjects = append(res.Subjects, sr)
		}
		if len(res.Subjects) > 0 || sem.IsCurrent {
			out.Semesters = append(out.Semesters, res)
		}
	}
	return out, nil
}

// ---- get_my_rating ----

type placeResult struct {
	Place          int      `json:"place"`
	Of             int      `json:"of"`
	Score          float64  `json:"score"`
	GapToNextPlace *float64 `json:"gapToNextPlace,omitempty"` // absent for the first place
}

type ratingResult struct {
	Scope   string      `json:"scope"`
	GPA     placeResult `json:"byGpa"`
	GPAPlus placeResult `json:"byGpaPlusAchievements"`
}

func myRating(ctx context.Context, s Services, a auth.Actor, args json.RawMessage) (any, error) {
	var in struct {
		Scope string `json:"scope"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := oneOf("scope", in.Scope, "group", "course"); err != nil {
		return nil, err
	}
	if in.Scope == "" {
		in.Scope = "group"
	}
	place := func(mode domain.RatingMode) (placeResult, error) {
		r, err := s.Performance.Rating(ctx, a, mode, in.Scope)
		if err != nil {
			return placeResult{}, err
		}
		p := placeResult{Place: r.Me.Rank, Of: len(r.Items), Score: r.Me.Score}
		var gap *float64
		for _, row := range r.Items {
			if d := row.Score - r.Me.Score; d > 0 && (gap == nil || d < *gap) {
				d = math.Round(d*100) / 100
				gap = &d
			}
		}
		p.GapToNextPlace = gap
		return p, nil
	}
	gpa, err := place(domain.ModeGPA)
	if err != nil {
		return nil, err
	}
	plus, err := place(domain.ModeGPAPlus)
	if err != nil {
		return nil, err
	}
	return ratingResult{Scope: in.Scope, GPA: gpa, GPAPlus: plus}, nil
}

// ---- get_my_risk ----

type riskResult struct {
	Level   domain.RiskLevel `json:"level"`
	Score   int              `json:"score"`
	Reasons []string         `json:"reasons"`
}

func myRisk(ctx context.Context, s Services, a auth.Actor) (any, error) {
	sum, err := s.Performance.Summary(ctx, a)
	if err != nil {
		return nil, err
	}
	r := riskResult{Level: sum.Risk.Level, Score: sum.Risk.Score, Reasons: sum.Risk.Reasons}
	if r.Reasons == nil {
		r.Reasons = []string{}
	}
	return r, nil
}

// ---- get_my_achievements ----

type achievementResult struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Level   string `json:"level"`
	Status  string `json:"status"`
	Points  int    `json:"points"`
	Comment string `json:"reviewComment,omitempty"`
}

type achievementsResult struct {
	TotalPoints int                 `json:"approvedPoints"`
	Count       int                 `json:"count"`
	Items       []achievementResult `json:"items"`
}

func myAchievements(ctx context.Context, s Services, a auth.Actor) (any, error) {
	list, err := s.Achievements.List(ctx, a, "", "")
	if err != nil {
		return nil, err
	}
	out := achievementsResult{Items: []achievementResult{}}
	for _, x := range list {
		if x.Status == "APPROVED" {
			out.TotalPoints += x.Points
		}
	}
	shown, total := capList(list)
	out.Count = total
	for _, x := range shown {
		r := achievementResult{Type: x.Type, Title: x.Title, Date: x.Date, Level: x.Level, Status: x.Status, Points: x.Points}
		if x.ReviewComment != nil && x.Status == "REJECTED" {
			r.Comment = *x.ReviewComment
		}
		out.Items = append(out.Items, r)
	}
	return out, nil
}

// ---- list_events ----

type eventResult struct {
	Title    string   `json:"title"`
	Type     string   `json:"type"`
	Start    string   `json:"startDate"`
	End      string   `json:"endDate"`
	Deadline *string  `json:"registrationDeadline,omitempty"`
	Tags     []string `json:"tags"`
	Online   bool     `json:"online"`
	City     *string  `json:"city,omitempty"`
	URL      *string  `json:"url,omitempty"`
}

type eventsResult struct {
	Count int           `json:"count"`
	Items []eventResult `json:"items"`
}

func listEvents(ctx context.Context, s Services, args json.RawMessage) (any, error) {
	var in struct {
		Type string `json:"type"`
		When string `json:"when"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := oneOf("type", in.Type, "HACKATHON", "OLYMPIAD", "CONFERENCE", "OTHER"); err != nil {
		return nil, err
	}
	if err := oneOf("when", in.When, "upcoming", "past", "all"); err != nil {
		return nil, err
	}
	list, err := s.Events.List(ctx, in.Type, in.When, "")
	if err != nil {
		return nil, err
	}
	shown, total := capList(list)
	out := eventsResult{Count: total, Items: []eventResult{}}
	for _, e := range shown {
		out.Items = append(out.Items, eventResult{Title: e.Title, Type: e.Type, Start: e.StartDate, End: e.EndDate, Deadline: e.RegistrationDeadline, Tags: e.Tags, Online: e.IsOnline, City: e.City, URL: e.URL})
	}
	return out, nil
}

// ---- recommend_events ----

type recommendedResult struct {
	eventResult
	Matched []string `json:"matched"`
	Score   float64  `json:"score"`
}

func recommendEvents(ctx context.Context, s Services, a auth.Actor) (any, error) {
	list, err := s.Recommender.ForStudent(ctx, a)
	if err != nil {
		return nil, err
	}
	out := struct {
		Count int                 `json:"count"`
		Items []recommendedResult `json:"items"`
	}{Count: len(list), Items: []recommendedResult{}}
	for _, r := range list {
		e := r.Event
		out.Items = append(out.Items, recommendedResult{
			eventResult: eventResult{Title: e.Title, Type: e.Type, Start: e.StartDate, End: e.EndDate, Deadline: e.RegistrationDeadline, Tags: e.Tags, Online: e.IsOnline, City: e.City, URL: e.URL},
			Matched:     r.Matched, Score: r.Score,
		})
	}
	return out, nil
}
