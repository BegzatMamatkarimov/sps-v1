package service

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Staff serves the advisor's group views and the student page for advisors and the dean
// (docs/api.md#advisor, docs/api.md#staff). Everything an advisor reads is scoped to their own group.
type Staff struct {
	q    *store.Queries
	perf *Performance
	ach  *Achievements
}

func NewStaff(pool *pgxpool.Pool, perf *Performance, ach *Achievements) *Staff {
	return &Staff{q: store.New(pool), perf: perf, ach: ach}
}

type GroupDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Course int    `json:"course"`
}

type RiskSplit struct {
	Low    int `json:"low"`
	Medium int `json:"medium"`
	High   int `json:"high"`
}

func (r *RiskSplit) add(l domain.RiskLevel) {
	switch l {
	case domain.RiskHigh:
		r.High++
	case domain.RiskMedium:
		r.Medium++
	default:
		r.Low++
	}
}

// OverviewDTO is GET /advisor/overview.
type OverviewDTO struct {
	Group          GroupDTO  `json:"group"`
	StudentCount   int       `json:"studentCount"`
	AvgGPA         *float64  `json:"avgGpa"`
	AttendanceRate *float64  `json:"attendanceRate,omitempty"`
	Risk           RiskSplit `json:"risk"`
	PendingReviews int       `json:"pendingReviews"`
}

// advisorGroup finds the group the advisor looks after; an advisor without a group has nothing to show.
func (s *Staff) advisorGroup(ctx context.Context, a auth.Actor) (store.GetAdvisorGroupRow, error) {
	if a.Role != auth.RoleAdvisor {
		return store.GetAdvisorGroupRow{}, httpx.ErrForbidden
	}
	g, err := s.q.GetAdvisorGroup(ctx, &a.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return g, httpx.ErrNotFound
	}
	return g, err
}

// mean of the values that exist (nil when there are none), unrounded.
func mean(vals []float64) *float64 {
	if len(vals) == 0 {
		return nil
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	m := sum / float64(len(vals))
	return &m
}

// Overview is the advisor dashboard: group numbers from one bulk snapshot load.
func (s *Staff) Overview(ctx context.Context, a auth.Actor) (OverviewDTO, error) {
	g, err := s.advisorGroup(ctx, a)
	if err != nil {
		return OverviewDTO{}, err
	}
	members, err := s.q.ListGroupMembers(ctx, g.ID)
	if err != nil {
		return OverviewDTO{}, err
	}
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return OverviewDTO{}, err
	}
	out := OverviewDTO{Group: GroupDTO{ID: g.ID, Name: g.Name, Course: int(g.Course)}, StudentCount: len(members)}
	var gpas, rates []float64
	for _, id := range ids {
		snap := sn.ByStudent[id]
		if snap == nil {
			out.Risk.add(domain.RiskLow)
			continue
		}
		out.Risk.add(snap.Risk.Level)
		if snap.GPA != nil {
			gpas = append(gpas, *snap.GPA)
		}
		if snap.AttendanceRate != nil {
			rates = append(rates, *snap.AttendanceRate)
		}
	}
	out.AvgGPA, out.AttendanceRate = round2(mean(gpas)), round2(mean(rates))
	if out.PendingReviews, err = s.countPending(ctx, g.ID); err != nil {
		return OverviewDTO{}, err
	}
	return out, nil
}

func (s *Staff) countPending(ctx context.Context, groupID string) (int, error) {
	n, err := s.q.CountPendingInGroup(ctx, groupID)
	return int(n), err
}

// StudentRowDTO is a row of the advisor's and the dean's student lists.
type StudentRowDTO struct {
	StudentID      string   `json:"studentId"`
	FullName       string   `json:"fullName"`
	StudentNumber  string   `json:"studentNumber,omitempty"`
	GroupName      string   `json:"groupName,omitempty"`
	GPA            *float64 `json:"gpa"`
	AttendanceRate *float64 `json:"attendanceRate,omitempty"`
	Risk           RiskDTO  `json:"risk"`
	Points         int      `json:"points"`
}

func rowOf(id, name, number, group string, snap *StudentSnapshot) StudentRowDTO {
	r := StudentRowDTO{StudentID: id, FullName: name, StudentNumber: number, GroupName: group, Risk: rulesRisk(domain.RiskLow, 0, nil)}
	if snap == nil {
		return r
	}
	r.GPA, r.AttendanceRate, r.Points = round2(snap.GPA), round2(snap.AttendanceRate), snap.Points
	r.Risk = snap.RiskDTO()
	return r
}

// matches reports whether q (any case) occurs in the name or the student number.
func matches(q, name, number string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" || strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(number), q)
}

// Students lists the advisor's group; risk ("LOW", "MEDIUM", "HIGH") and q are optional filters.
func (s *Staff) Students(ctx context.Context, a auth.Actor, risk, q string) ([]StudentRowDTO, error) {
	g, err := s.advisorGroup(ctx, a)
	if err != nil {
		return nil, err
	}
	members, err := s.q.ListGroupMembers(ctx, g.ID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := []StudentRowDTO{}
	for _, m := range members {
		if !matches(q, m.FullName, m.StudentNumber) {
			continue
		}
		row := rowOf(m.StudentID, m.FullName, m.StudentNumber, g.Name, sn.ByStudent[m.StudentID])
		if risk != "" && string(row.Risk.Level) != risk {
			continue
		}
		out = append(out, row)
	}
	return out, nil
}

// ProfileDTO is GET /students/{id}: everything the student page shows.
type ProfileDTO struct {
	User         User             `json:"user"`
	Summary      SummaryDTO       `json:"summary"`
	Grades       []GradeRowDTO    `json:"grades"`
	GPATrend     TrendDTO         `json:"gpaTrend"`
	Attendance   AttendanceDTO    `json:"attendance"`
	Achievements []AchievementDTO `json:"achievements"`
}

// mayView checks the actor's right to see one student: the dean sees everybody, an advisor their own
// group. Everything else, and every unknown id, is "not found".
func (s *Staff) mayView(ctx context.Context, a auth.Actor, studentID string) error {
	if a.Role != auth.RoleAdvisor && a.Role != auth.RoleDean {
		return httpx.ErrForbidden
	}
	if !httpx.IsUUID(studentID) {
		return httpx.ErrNotFound
	}
	g, err := s.q.GetStudentGroup(ctx, studentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound
	}
	if err != nil {
		return err
	}
	if a.Role == auth.RoleAdvisor {
		own, err := s.advisorGroup(ctx, a) // the same single group every advisor page works with
		if err != nil || own.ID != g.GroupID {
			return httpx.ErrNotFound
		}
	}
	return nil
}

// Profile returns the read-only student page data (current semester grades).
func (s *Staff) Profile(ctx context.Context, a auth.Actor, studentID string) (ProfileDTO, error) {
	if err := s.mayView(ctx, a, studentID); err != nil {
		return ProfileDTO{}, err
	}
	u, err := s.q.GetUserCard(ctx, studentID)
	if err != nil {
		return ProfileDTO{}, err
	}
	out := ProfileDTO{User: toUser(u.ID, u.Email, u.FullName, auth.Role(u.Role), u.Locale, u.GroupID, u.GroupName, u.StudentNumber)}
	view, err := s.perf.ViewOf(ctx, studentID)
	if err != nil {
		return out, err
	}
	out.Summary, out.Grades, out.GPATrend, out.Attendance = view.Summary, view.Grades.Items, view.GPATrend, view.Attendance
	out.Achievements, err = s.ach.ListOf(ctx, studentID)
	return out, err
}

// AdvisorRatingDTO is GET /advisor/rating.
type AdvisorRatingDTO struct {
	Items []RatingRowDTO `json:"items"`
}

// Rating ranks the advisor's own group; the group comes from the token, never from a parameter.
func (s *Staff) Rating(ctx context.Context, a auth.Actor, mode domain.RatingMode) (AdvisorRatingDTO, error) {
	g, err := s.advisorGroup(ctx, a)
	if err != nil {
		return AdvisorRatingDTO{}, err
	}
	rows, err := s.perf.GroupRating(ctx, g.ID, mode)
	return AdvisorRatingDTO{Items: rows}, err
}
