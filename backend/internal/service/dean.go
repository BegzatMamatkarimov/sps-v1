package service

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Dean serves the dean's analytics and student lists over the whole faculty (docs/api.md#dean).
type Dean struct {
	q    *store.Queries
	perf *Performance
}

func NewDean(pool *pgxpool.Pool, perf *Performance) *Dean {
	return &Dean{q: store.New(pool), perf: perf}
}

// achievementTypes lists the types in a fixed order so the chart always has the same bars.
var achievementTypes = []string{"HACKATHON", "OLYMPIAD", "CERTIFICATE", "PUBLICATION", "SPORT"}

type DeanTotals struct {
	Students       int      `json:"students"`
	AvgGPA         *float64 `json:"avgGpa"`
	AttendanceRate *float64 `json:"attendanceRate,omitempty"`
	AtRisk         int      `json:"atRisk"`
}

type DeanGroupDTO struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Course         int       `json:"course"`
	Students       int       `json:"students"`
	AvgGPA         *float64  `json:"avgGpa"`
	AttendanceRate *float64  `json:"attendanceRate,omitempty"`
	Risk           RiskSplit `json:"risk"`
	Points         int       `json:"points"`
}

type LetterCount struct {
	Letter string `json:"letter"`
	Count  int    `json:"count"`
}

type TypeCount struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// AnalyticsDTO is GET /dean/analytics.
type AnalyticsDTO struct {
	Totals             DeanTotals     `json:"totals"`
	Groups             []DeanGroupDTO `json:"groups"`
	GradeDistribution  []LetterCount  `json:"gradeDistribution"`
	AchievementsByType []TypeCount    `json:"achievementsByType"`
	TopStudents        []RatingRowDTO `json:"topStudents"`
}

const topStudentsCount = 5

// loadAll loads every student with their snapshot (one query per table).
func (s *Dean) loadAll(ctx context.Context, groupID, q *string) ([]store.ListStudentsForDeanRow, *Snapshots, error) {
	people, err := s.q.ListStudentsForDean(ctx, store.ListStudentsForDeanParams{GroupID: groupID, Q: q})
	if err != nil {
		return nil, nil, err
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	return people, sn, err
}

// Analytics aggregates the whole faculty from one bulk snapshot load. semesterID (empty: the current one)
// only selects the semester of the grade distribution.
func (s *Dean) Analytics(ctx context.Context, a auth.Actor, semesterID string) (AnalyticsDTO, error) {
	out := AnalyticsDTO{Groups: []DeanGroupDTO{}, GradeDistribution: []LetterCount{}, AchievementsByType: []TypeCount{}, TopStudents: []RatingRowDTO{}}
	if err := requireDean(a); err != nil {
		return out, err
	}
	people, sn, err := s.loadAll(ctx, nil, nil)
	if err != nil {
		return out, err
	}
	sem, err := resolveSemester(sn, semesterID)
	if err != nil {
		return out, err
	}
	groups, err := s.q.ListGroupsOverview(ctx)
	if err != nil {
		return out, err
	}
	type acc struct {
		gpas, rates []float64
		risk        RiskSplit
		points, n   int
	}
	byGroup := map[string]*acc{}
	var all acc
	letters := map[string]int{}
	var peers []peer
	for _, p := range people {
		snap := sn.ByStudent[p.StudentID]
		g := byGroup[p.GroupID]
		if g == nil {
			g = &acc{}
			byGroup[p.GroupID] = g
		}
		peers = append(peers, peer{p.StudentID, p.FullName, p.GroupName})
		g.n++
		all.n++
		if snap == nil {
			g.risk.add(domain.RiskLow)
			all.risk.add(domain.RiskLow)
			continue
		}
		for _, x := range []*acc{g, &all} {
			x.risk.add(snap.Risk.Level)
			x.points += snap.Points
			if snap.GPA != nil {
				x.gpas = append(x.gpas, *snap.GPA)
			}
			if snap.AttendanceRate != nil {
				x.rates = append(x.rates, *snap.AttendanceRate)
			}
		}
		if sem != nil {
			for _, o := range snap.Offerings {
				if o.SemesterID == sem.ID && o.Letter != nil {
					letters[*o.Letter]++
				}
			}
		}
	}
	out.Totals = DeanTotals{Students: all.n, AvgGPA: round2(mean(all.gpas)), AttendanceRate: round2(mean(all.rates)), AtRisk: all.risk.Medium + all.risk.High}
	for _, g := range groups {
		a := byGroup[g.ID]
		if a == nil {
			a = &acc{}
		}
		out.Groups = append(out.Groups, DeanGroupDTO{ID: g.ID, Name: g.Name, Course: int(g.Course), Students: a.n, AvgGPA: round2(mean(a.gpas)), AttendanceRate: round2(mean(a.rates)), Risk: a.risk, Points: a.points})
	}
	for i := len(sn.Cfg.Scale) - 1; i >= 0; i-- { // best letter first
		l := sn.Cfg.Scale[i].Letter
		out.GradeDistribution = append(out.GradeDistribution, LetterCount{Letter: l, Count: letters[l]})
	}
	counts, err := s.q.CountApprovedByType(ctx)
	if err != nil {
		return out, err
	}
	byType := map[string]int{}
	for _, c := range counts {
		byType[c.Type] = int(c.N)
	}
	for _, t := range achievementTypes {
		out.AchievementsByType = append(out.AchievementsByType, TypeCount{Type: t, Count: byType[t]})
	}
	if len(peers) > 0 {
		ps := &peerSet{sn: sn, entries: make([]domain.Entry, len(peers)), groupName: map[string]string{}}
		for i, p := range peers {
			snap := sn.ByStudent[p.id]
			gpa := 0.0
			if snap != nil && snap.GPA != nil {
				gpa = *snap.GPA
			}
			pts := 0
			if snap != nil {
				pts = snap.Points
			}
			ps.entries[i] = domain.Entry{StudentID: p.id, Name: p.name, GPA: gpa, Points: pts}
			ps.groupName[p.id] = p.group
		}
		rows, _ := ps.rank(domain.ModeGPAPlus)
		out.TopStudents = rows[:min(topStudentsCount, len(rows))]
	}
	return out, nil
}

// DeanGroupRow is an entry of GET /dean/groups.
type DeanGroupRow struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Course      int     `json:"course"`
	AdvisorID   *string `json:"advisorId"`
	AdvisorName string  `json:"advisorName"`
	Students    int     `json:"students"`
}

// Groups lists every group with its advisor and size.
func (s *Dean) Groups(ctx context.Context, a auth.Actor) ([]DeanGroupRow, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	rows, err := s.q.ListGroupsOverview(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DeanGroupRow, len(rows))
	for i, g := range rows {
		out[i] = DeanGroupRow{ID: g.ID, Name: g.Name, Course: int(g.Course), AdvisorID: g.AdvisorID, AdvisorName: g.AdvisorName, Students: int(g.Students)}
	}
	return out, nil
}

// StudentsFilter holds the optional filters and the page of GET /dean/students.
type StudentsFilter struct {
	GroupID, Risk, Q string
	Page, Limit      int
}

// Students lists students of the whole faculty, filtered and paged; the order is by name.
// An unknown group is "not found".
func (s *Dean) Students(ctx context.Context, a auth.Actor, f StudentsFilter) ([]StudentRowDTO, int, error) {
	if err := requireDean(a); err != nil {
		return nil, 0, err
	}
	var group, q *string
	if f.GroupID != "" {
		groups, err := s.q.ListGroupsOverview(ctx)
		if err != nil {
			return nil, 0, err
		}
		if !slices.ContainsFunc(groups, func(g store.ListGroupsOverviewRow) bool { return g.ID == f.GroupID }) {
			return nil, 0, httpx.ErrNotFound
		}
		group = &f.GroupID
	}
	if text := strings.TrimSpace(f.Q); text != "" {
		q = &text
	}
	people, err := s.q.ListStudentsForDean(ctx, store.ListStudentsForDeanParams{GroupID: group, Q: q})
	if err != nil {
		return nil, 0, err
	}
	if f.Risk == "" {
		// no filter on the computed risk: only the students of the page need their snapshots
		total := len(people)
		from := min((f.Page-1)*f.Limit, total)
		page := people[from:min(from+f.Limit, total)]
		ids := make([]string, len(page))
		for i, p := range page {
			ids[i] = p.StudentID
		}
		sn, err := s.perf.LoadSnapshots(ctx, ids)
		if err != nil {
			return nil, 0, err
		}
		rows := make([]StudentRowDTO, len(page))
		for i, p := range page {
			rows[i] = rowOf(p.StudentID, p.FullName, p.StudentNumber, p.GroupName, sn.ByStudent[p.StudentID])
		}
		return rows, total, nil
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	rows := make([]StudentRowDTO, 0, len(people))
	for _, p := range people {
		row := rowOf(p.StudentID, p.FullName, p.StudentNumber, p.GroupName, sn.ByStudent[p.StudentID])
		if string(row.Risk.Level) == f.Risk {
			rows = append(rows, row)
		}
	}
	total := len(rows)
	from := min((f.Page-1)*f.Limit, total)
	return rows[from:min(from+f.Limit, total)], total, nil
}
