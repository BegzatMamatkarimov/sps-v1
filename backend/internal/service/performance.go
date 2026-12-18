package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Performance computes the student-facing numbers: grades, GPA, attendance, risk, rating.
// All formulas are in internal/domain; this service loads data (in bulk) and enforces ownership.
type Performance struct {
	q   *store.Queries
	now func() time.Time // the cut-off of the ML features; nil means time.Now
}

func NewPerformance(q *store.Queries) *Performance { return &Performance{q: q} }

// NewPerformanceAt is NewPerformance with an injected clock (nil keeps time.Now).
func NewPerformanceAt(q *store.Queries, now func() time.Time) *Performance {
	return &Performance{q: q, now: now}
}

func (s *Performance) clock() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}

// round2 rounds to 2 decimals for output; calculations stay unrounded.
func round2(v *float64) *float64 {
	if v == nil {
		return nil
	}
	r := math.Round(*v*100+1e-9) / 100 // the epsilon absorbs float noise at x.xx5
	return &r
}

// requireStudent: the /student/* area serves a student's own data only.
func requireStudent(a auth.Actor) error {
	if a.Role != auth.RoleStudent {
		return httpx.ErrForbidden
	}
	return nil
}

// snapshotOf loads the snapshot of one student. Callers have already decided that the actor may see them.
func (s *Performance) snapshotOf(ctx context.Context, studentID string) (*Snapshots, *StudentSnapshot, error) {
	sn, err := s.LoadSnapshots(ctx, []string{studentID})
	if err != nil {
		return nil, nil, err
	}
	return sn, sn.ByStudent[studentID], nil
}

// ---- semesters ----

type SemesterDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	IsCurrent bool   `json:"isCurrent"`
}

// Semesters lists all semesters, newest first. They are reference data shared by every role, so the method
// needs no actor: there is nothing to own or to hide.
func (s *Performance) Semesters(ctx context.Context) ([]SemesterDTO, error) {
	sems, err := s.LoadSemesters(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SemesterDTO, len(sems))
	for i, sm := range sems {
		out[i] = SemesterDTO{
			ID: sm.ID, Name: sm.Name, IsCurrent: sm.IsCurrent,
			StartDate: sm.StartDate.Format("2006-01-02"), EndDate: sm.EndDate.Format("2006-01-02"),
		}
	}
	return out, nil
}

// ---- summary ----

// RiskMethod says how a risk level was computed.
type RiskMethod string

const (
	RiskMethodRules RiskMethod = "RULES"
	RiskMethodML    RiskMethod = "ML"
)

type RiskDTO struct {
	Level   domain.RiskLevel `json:"level"`
	Score   int              `json:"score"`
	Reasons []string         `json:"reasons"`
	Method  RiskMethod       `json:"method"`
	// Probability is the model's estimate under ML; absent under RULES.
	Probability *float64 `json:"probability,omitempty"`
}

// rulesRisk builds the RULES answer (never a nil reasons list).
func rulesRisk(level domain.RiskLevel, score int, reasons []string) RiskDTO {
	if reasons == nil {
		reasons = []string{}
	}
	return RiskDTO{Level: level, Score: score, Reasons: reasons, Method: RiskMethodRules}
}

type PlaceDTO struct {
	Place int `json:"place"`
	Of    int `json:"of"`
}

type SummaryDTO struct {
	GPA            *float64 `json:"gpa"`
	SemesterGPA    *float64 `json:"semesterGpa,omitempty"`
	CreditsEarned  int      `json:"creditsEarned"`
	AttendanceRate *float64 `json:"attendanceRate,omitempty"`
	Rank           struct {
		GPA     PlaceDTO `json:"gpa"`
		GPAPlus PlaceDTO `json:"gpaPlus"`
	} `json:"rank"`
	Risk         RiskDTO `json:"risk"`
	Achievements struct {
		Approved int `json:"approved"`
		Pending  int `json:"pending"`
		Points   int `json:"points"`
	} `json:"achievements"`
}

// Summary is the dashboard data of the calling student. Ranks are within the student's group.
// The group is loaded once (one query per table); the caller's own numbers come from the same load.
func (s *Performance) Summary(ctx context.Context, a auth.Actor) (SummaryDTO, error) {
	if err := requireStudent(a); err != nil {
		return SummaryDTO{}, err
	}
	return s.SummaryOf(ctx, a.UserID)
}

// SummaryOf is the dashboard data of one student (staff pages use it after their own access check).
func (s *Performance) SummaryOf(ctx context.Context, studentID string) (SummaryDTO, error) {
	ps, err := s.loadPeersOf(ctx, studentID, "group")
	if err != nil {
		return SummaryDTO{}, err
	}
	return summaryFrom(ps, studentID), nil
}

// summaryFrom computes the dashboard numbers of one member of an already loaded peer set.
func summaryFrom(ps *peerSet, studentID string) SummaryDTO {
	var out SummaryDTO
	sn, me := ps.sn, ps.sn.ByStudent[studentID]
	out.GPA = round2(me.GPA)
	if sn.Current != nil {
		out.SemesterGPA = round2(domain.GPA(me.CompletedIn(sn.Current.ID)))
	}
	out.CreditsEarned = domain.CreditsEarned(me.Completed, sn.Cfg.Risk.DebtBelow)
	out.AttendanceRate = round2(me.AttendanceRate)
	out.Risk = me.RiskDTO()
	out.Achievements.Approved, out.Achievements.Pending, out.Achievements.Points = me.Approved, me.Pending, me.Points

	rows, mine := ps.rank(domain.ModeGPA)
	out.Rank.GPA = PlaceDTO{Place: mine.Rank, Of: len(rows)}
	rows, mine = ps.rank(domain.ModeGPAPlus)
	out.Rank.GPAPlus = PlaceDTO{Place: mine.Rank, Of: len(rows)}
	return out
}

// ---- grades ----

type SubjectDTO struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Credits int    `json:"credits"`
}

type GradeRowDTO struct {
	OfferingID  string     `json:"offeringId"`
	Subject     SubjectDTO `json:"subject"`
	TeacherName string     `json:"teacherName"`
	RK1         *float64   `json:"rk1,omitempty"`
	RK2         *float64   `json:"rk2,omitempty"`
	Exam        *float64   `json:"exam,omitempty"`
	Total       *int       `json:"total,omitempty"`
	Letter      *string    `json:"letter,omitempty"`
	Points      *float64   `json:"points,omitempty"`
}

type GradesDTO struct {
	Items       []GradeRowDTO `json:"items"`
	SemesterGPA *float64      `json:"semesterGpa,omitempty"`
}

// Grades returns the rows of one semester (the current one by default) and its GPA.
// An unknown semester id is a 404.
func (s *Performance) Grades(ctx context.Context, a auth.Actor, semesterID string) (GradesDTO, error) {
	if err := requireStudent(a); err != nil {
		return GradesDTO{Items: []GradeRowDTO{}}, err
	}
	return s.GradesOf(ctx, a.UserID, semesterID)
}

// GradesOf is Grades for any student the caller may see.
func (s *Performance) GradesOf(ctx context.Context, studentID, semesterID string) (GradesDTO, error) {
	sn, me, err := s.snapshotOf(ctx, studentID)
	if err != nil {
		return GradesDTO{Items: []GradeRowDTO{}}, err
	}
	return gradesFrom(sn, me, semesterID)
}

func gradesFrom(sn *Snapshots, me *StudentSnapshot, semesterID string) (GradesDTO, error) {
	out := GradesDTO{Items: []GradeRowDTO{}}
	sem, err := resolveSemester(sn, semesterID)
	if err != nil || sem == nil {
		return out, err
	}
	for _, o := range me.RowsIn(sem.ID) {
		out.Items = append(out.Items, GradeRowDTO{
			OfferingID: o.OfferingID, TeacherName: o.TeacherName,
			Subject: SubjectDTO{Code: o.SubjectCode, Name: o.SubjectName, Credits: o.Credits},
			RK1:     o.RK1, RK2: o.RK2, Exam: o.Exam, Total: o.Total, Letter: o.Letter, Points: o.Points,
		})
	}
	out.SemesterGPA = round2(domain.GPA(me.CompletedIn(sem.ID)))
	return out, nil
}

// resolveSemester returns the requested semester, the current one when id is empty (nil when there is
// none), or ErrNotFound for an unknown id.
func resolveSemester(sn *Snapshots, id string) (*Semester, error) {
	if id == "" {
		return sn.Current, nil
	}
	if sem := sn.Semester(id); sem != nil {
		return sem, nil
	}
	return nil, httpx.ErrNotFound
}

// ---- trend ----

type TrendPointDTO struct {
	SemesterID string  `json:"semesterId"`
	Name       string  `json:"name"`
	GPA        float64 `json:"gpa"`
}

type TrendDTO struct {
	Items []TrendPointDTO `json:"items"`
}

// GPATrend is the GPA of every completed semester, oldest first.
func (s *Performance) GPATrend(ctx context.Context, a auth.Actor) (TrendDTO, error) {
	if err := requireStudent(a); err != nil {
		return TrendDTO{Items: []TrendPointDTO{}}, err
	}
	return s.GPATrendOf(ctx, a.UserID)
}

// GPATrendOf is GPATrend for any student the caller may see.
func (s *Performance) GPATrendOf(ctx context.Context, studentID string) (TrendDTO, error) {
	sn, me, err := s.snapshotOf(ctx, studentID)
	if err != nil {
		return TrendDTO{Items: []TrendPointDTO{}}, err
	}
	return trendFrom(sn, me), nil
}

func trendFrom(sn *Snapshots, me *StudentSnapshot) TrendDTO {
	out := TrendDTO{Items: []TrendPointDTO{}}
	for _, p := range domain.GPAByTrend(me.Completed) {
		if sem := sn.Semester(p.Semester); sem != nil {
			out.Items = append(out.Items, TrendPointDTO{SemesterID: sem.ID, Name: sem.Name, GPA: *round2(&p.GPA)})
		}
	}
	return out
}

// groupOf returns the group id of a student, or ErrNotFound for a user without a student profile.
func (s *Performance) groupOf(ctx context.Context, userID string) (string, error) {
	u, err := s.q.GetUserCard(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && u.GroupID == nil) {
		return "", httpx.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return *u.GroupID, nil
}

// ---- attendance ----

type AttendanceRowDTO struct {
	OfferingID  string   `json:"offeringId"`
	SubjectName string   `json:"subjectName"`
	Present     int      `json:"present"`
	Late        int      `json:"late"`
	Absent      int      `json:"absent"`
	Excused     int      `json:"excused"`
	Rate        *float64 `json:"rate,omitempty"`
}

type AttendanceDTO struct {
	Rate  *float64           `json:"rate,omitempty"`
	Items []AttendanceRowDTO `json:"items"`
}

// Attendance returns the counts and rates of one semester (the current one by default).
func (s *Performance) Attendance(ctx context.Context, a auth.Actor, semesterID string) (AttendanceDTO, error) {
	if err := requireStudent(a); err != nil {
		return AttendanceDTO{Items: []AttendanceRowDTO{}}, err
	}
	return s.AttendanceOf(ctx, a.UserID, semesterID)
}

// AttendanceOf is Attendance for any student the caller may see.
func (s *Performance) AttendanceOf(ctx context.Context, studentID, semesterID string) (AttendanceDTO, error) {
	sn, me, err := s.snapshotOf(ctx, studentID)
	if err != nil {
		return AttendanceDTO{Items: []AttendanceRowDTO{}}, err
	}
	return attendanceFrom(sn, me, semesterID)
}

func attendanceFrom(sn *Snapshots, me *StudentSnapshot, semesterID string) (AttendanceDTO, error) {
	out := AttendanceDTO{Items: []AttendanceRowDTO{}}
	sem, err := resolveSemester(sn, semesterID)
	if err != nil || sem == nil {
		return out, err
	}
	var total domain.AttendanceCounts
	for _, o := range me.RowsIn(sem.ID) {
		total = total.Add(o.Counts)
		out.Items = append(out.Items, AttendanceRowDTO{
			OfferingID: o.OfferingID, SubjectName: o.SubjectName,
			Present: o.Counts.Present, Late: o.Counts.Late, Absent: o.Counts.Absent, Excused: o.Counts.Excused,
			Rate: round2(domain.AttendanceRate(o.Counts)),
		})
	}
	out.Rate = round2(domain.AttendanceRate(total))
	return out, nil
}

// StudentView is everything the staff student page shows, computed from one snapshot load.
type StudentView struct {
	Summary    SummaryDTO
	Grades     GradesDTO // the current semester
	GPATrend   TrendDTO
	Attendance AttendanceDTO // the current semester
}

// ViewOf loads the student's group once and derives the four views from that load.
func (s *Performance) ViewOf(ctx context.Context, studentID string) (StudentView, error) {
	ps, err := s.loadPeersOf(ctx, studentID, "group")
	if err != nil {
		return StudentView{}, err
	}
	me := ps.sn.ByStudent[studentID]
	v := StudentView{Summary: summaryFrom(ps, studentID), GPATrend: trendFrom(ps.sn, me)}
	if v.Grades, err = gradesFrom(ps.sn, me, ""); err != nil {
		return v, err
	}
	v.Attendance, err = attendanceFrom(ps.sn, me, "")
	return v, err
}
