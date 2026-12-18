package service

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Teacher serves the teacher's read models: only the offerings the actor teaches, with the
// computed snapshots of the students of those offerings' groups (docs/api.md#teacher).
type Teacher struct {
	now  func() time.Time
	pool *pgxpool.Pool
	q    *store.Queries
	perf *Performance

	notify *Notifier
}

// SetNotifier turns on the risk-change notices after a grade or attendance write.
func (s *Teacher) SetNotifier(n *Notifier) { s.notify = n }

func NewTeacher(pool *pgxpool.Pool, perf *Performance) *Teacher {
	return &Teacher{now: time.Now, pool: pool, q: store.New(pool), perf: perf}
}

// SetClock replaces the clock of the date rules (tests).
func (s *Teacher) SetClock(now func() time.Time) { s.now = now }

func requireTeacher(a auth.Actor) error {
	if a.Role != auth.RoleTeacher {
		return httpx.ErrForbidden
	}
	return nil
}

// OfferingStudent is one student of a teacher's offering with the numbers computed for them.
type OfferingStudent struct {
	StudentID string
	FullName  string
	Row       *OfferingRow // the student's row of this offering (nil: no components yet)
	Snapshot  *StudentSnapshot
}

// TeacherOffering is an offering of the teacher with the students of its group.
type TeacherOffering struct {
	ID           string
	SemesterID   string
	SemesterName string
	SemesterFrom time.Time
	SemesterTo   time.Time
	SubjectCode  string
	SubjectName  string
	Credits      int
	GroupID      string
	GroupName    string
	Students     []OfferingStudent
}

// offeringKey is what the two offering queries have in common.
type offeringKey struct {
	ID, SemesterID, SubjectCode, SubjectName, GroupID, GroupName string
	Credits                                                      int
}

// Offerings returns the actor's offerings of a semester (the current one when semesterID is empty)
// with their students and computed snapshots, loaded with one query per table.
func (s *Teacher) Offerings(ctx context.Context, a auth.Actor, semesterID string) ([]TeacherOffering, error) {
	if err := requireTeacher(a); err != nil {
		return nil, err
	}
	sems, err := s.perf.LoadSemesters(ctx)
	if err != nil {
		return nil, err
	}
	if semesterID == "" {
		for _, sm := range sems {
			if sm.IsCurrent {
				semesterID = sm.ID
			}
		}
		if semesterID == "" {
			return []TeacherOffering{}, nil
		}
	} else if !slices.ContainsFunc(sems, func(sm Semester) bool { return sm.ID == semesterID }) {
		return nil, httpx.ErrNotFound // an unknown semester, like on the student pages
	}
	rows, err := s.q.ListTeacherOfferings(ctx, store.ListTeacherOfferingsParams{TeacherID: a.UserID, SemesterID: &semesterID})
	if err != nil {
		return nil, err
	}
	keys := make([]offeringKey, len(rows))
	for i, r := range rows {
		keys[i] = offeringKey{r.ID, r.SemesterID, r.SubjectCode, r.SubjectName, r.GroupID, r.GroupName, int(r.Credits)}
	}
	out, err := s.assemble(ctx, keys)
	bySemester := make(map[string]Semester, len(sems))
	for _, sm := range sems {
		bySemester[sm.ID] = sm
	}
	for i := range out {
		sm := bySemester[out[i].SemesterID]
		out[i].SemesterName, out[i].SemesterFrom, out[i].SemesterTo = sm.Name, sm.StartDate, sm.EndDate
	}
	return out, err
}

// Offering returns one own offering with its students; another teacher's offering is "not found".
func (s *Teacher) Offering(ctx context.Context, a auth.Actor, id string) (TeacherOffering, error) {
	if err := requireTeacher(a); err != nil {
		return TeacherOffering{}, err
	}
	if !httpx.IsUUID(id) {
		return TeacherOffering{}, httpx.ErrNotFound
	}
	r, err := s.q.GetTeacherOffering(ctx, store.GetTeacherOfferingParams{ID: id, TeacherID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return TeacherOffering{}, httpx.ErrNotFound
	}
	if err != nil {
		return TeacherOffering{}, err
	}
	out, err := s.assemble(ctx, []offeringKey{{r.ID, r.SemesterID, r.SubjectCode, r.SubjectName, r.GroupID, r.GroupName, int(r.Credits)}})
	if err != nil || len(out) == 0 {
		return TeacherOffering{}, err
	}
	o := out[0]
	o.SemesterName, o.SemesterFrom, o.SemesterTo = r.SemesterName, r.SemesterStart.Time, r.SemesterEnd.Time
	return o, nil
}

// assemble loads the students of the offerings' groups and their snapshots (one query per table).
func (s *Teacher) assemble(ctx context.Context, keys []offeringKey) ([]TeacherOffering, error) {
	out := make([]TeacherOffering, 0, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	var groupIDs []string
	seen := map[string]bool{}
	for _, r := range keys {
		if !seen[r.GroupID] {
			seen[r.GroupID] = true
			groupIDs = append(groupIDs, r.GroupID)
		}
	}
	people, err := s.q.ListStudentsOfGroups(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	byGroup := map[string][]store.ListStudentsOfGroupsRow{}
	var studentIDs []string
	for _, p := range people {
		byGroup[p.GroupID] = append(byGroup[p.GroupID], p)
		studentIDs = append(studentIDs, p.StudentID)
	}
	sn, err := s.perf.LoadSnapshots(ctx, studentIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range keys {
		o := TeacherOffering{ID: r.ID, SemesterID: r.SemesterID, SubjectCode: r.SubjectCode, SubjectName: r.SubjectName, Credits: r.Credits, GroupID: r.GroupID, GroupName: r.GroupName}
		for _, p := range byGroup[r.GroupID] {
			snap := sn.ByStudent[p.StudentID]
			st := OfferingStudent{StudentID: p.StudentID, FullName: p.FullName, Snapshot: snap}
			if snap != nil {
				for _, row := range snap.Offerings {
					if row.OfferingID == r.ID {
						st.Row = row
					}
				}
			}
			o.Students = append(o.Students, st)
		}
		out = append(out, o)
	}
	return out, nil
}

// AtRiskDTO is a student of an own offering with MEDIUM or HIGH risk.
type AtRiskDTO struct {
	StudentID string  `json:"studentId"`
	FullName  string  `json:"fullName"`
	GroupName string  `json:"groupName"`
	Risk      RiskDTO `json:"risk"`
}

// AtRisk lists the students of the actor's offerings (current semester) whose risk is MEDIUM or HIGH,
// each once, the highest risk first.
func (s *Teacher) AtRisk(ctx context.Context, a auth.Actor) ([]AtRiskDTO, error) {
	offerings, err := s.Offerings(ctx, a, "")
	if err != nil {
		return nil, err
	}
	out := []AtRiskDTO{}
	seen := map[string]bool{}
	for _, o := range offerings {
		for _, st := range o.Students {
			if seen[st.StudentID] || st.Snapshot == nil || st.Snapshot.Risk.Level == domain.RiskLow {
				continue
			}
			seen[st.StudentID] = true
			out = append(out, AtRiskDTO{StudentID: st.StudentID, FullName: st.FullName, GroupName: o.GroupName, Risk: st.Snapshot.RiskDTO()})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Risk.Score != out[j].Risk.Score {
			return out[i].Risk.Score > out[j].Risk.Score
		}
		return out[i].FullName < out[j].FullName
	})
	return out, nil
}

// OfferingStatsDTO summarises one own offering.
type OfferingStatsDTO struct {
	Subject        string         `json:"subject"`
	GroupName      string         `json:"groupName"`
	StudentCount   int            `json:"studentCount"`
	AvgTotal       *float64       `json:"avgTotal,omitempty"`
	GradedCount    int            `json:"gradedCount"`
	Distribution   map[string]int `json:"gradeDistribution"`
	AttendanceRate *float64       `json:"attendanceRate,omitempty"`
	AtRiskCount    int            `json:"atRiskCount"`
}

// OfferingStats returns the statistics of the actor's offerings of the current semester. subject, when
// not empty, keeps the offerings whose subject name or code contains it (case-insensitive).
func (s *Teacher) OfferingStats(ctx context.Context, a auth.Actor, subject string) ([]OfferingStatsDTO, error) {
	offerings, err := s.Offerings(ctx, a, "")
	if err != nil {
		return nil, err
	}
	out := []OfferingStatsDTO{}
	for _, o := range offerings {
		if subject != "" && !containsFold(o.SubjectName, subject) && !containsFold(o.SubjectCode, subject) {
			continue
		}
		st := OfferingStatsDTO{Subject: o.SubjectName, GroupName: o.GroupName, StudentCount: len(o.Students), Distribution: map[string]int{}}
		var sum float64
		var att domain.AttendanceCounts
		for _, x := range o.Students {
			if x.Snapshot != nil && x.Snapshot.Risk.Level != domain.RiskLow {
				st.AtRiskCount++
			}
			if x.Row == nil {
				continue
			}
			att = att.Add(x.Row.Counts)
			if x.Row.Total != nil {
				st.GradedCount++
				sum += float64(*x.Row.Total)
				if x.Row.Letter != nil {
					st.Distribution[*x.Row.Letter]++
				}
			}
		}
		if st.GradedCount > 0 {
			avg := sum / float64(st.GradedCount)
			st.AvgTotal = round2(&avg)
		}
		st.AttendanceRate = round2(domain.AttendanceRate(att))
		out = append(out, st)
	}
	return out, nil
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(strings.TrimSpace(sub)))
}
