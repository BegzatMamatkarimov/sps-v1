package service

import (
	"context"
	"fmt"
	"sort"

	"sps/internal/domain"
)

// OfferingRow is a student's view of one offering: raw components, computed total and attendance.
type OfferingRow struct {
	OfferingID  string
	SemesterID  string
	SubjectCode string
	SubjectName string
	TeacherName string
	Credits     int
	RK1, RK2    *float64
	Exam        *float64
	Total       *int
	Letter      *string
	Points      *float64
	Counts      domain.AttendanceCounts
}

// StudentSnapshot is everything computed for one student: rows, GPA, trend, attendance, risk, points.
type StudentSnapshot struct {
	StudentID         string
	Offerings         []*OfferingRow // all semesters, oldest semester first, then by subject
	Completed         []domain.Completed
	GPA               *float64 // cumulative, unrounded
	Attendance        domain.AttendanceCounts
	CurrentAttendance domain.AttendanceCounts
	AttendanceRate    *float64    // the rate used for risk: current semester, all-time when it has no records
	Risk              domain.Risk // the effective risk: the rules' result, or the model's level under risk_method ML
	RulesRisk         domain.Risk // always the rules' result, for the comparison page
	Method            RiskMethod
	Probability       *float64 // the model's probability under ML
	Approved          int
	Pending           int
	Points            int
}

// Snapshots is the result of one bulk load.
type Snapshots struct {
	Cfg       PerfConfig
	Semesters []Semester // newest first, as loaded
	Current   *Semester
	ByStudent map[string]*StudentSnapshot
}

// Semester returns a semester by id.
func (sn *Snapshots) Semester(id string) *Semester {
	for i := range sn.Semesters {
		if sn.Semesters[i].ID == id {
			return &sn.Semesters[i]
		}
	}
	return nil
}

// LoadSnapshots computes the snapshots of any number of students with one query per table
// (grades, attendance, achievements, settings, scale, semesters): no per-student queries.
func (s *Performance) LoadSnapshots(ctx context.Context, studentIDs []string) (*Snapshots, error) {
	cfg, err := s.LoadConfig(ctx)
	if err != nil {
		return nil, err
	}
	sems, err := s.LoadSemesters(ctx)
	if err != nil {
		return nil, err
	}
	out := &Snapshots{Cfg: cfg, Semesters: sems, ByStudent: make(map[string]*StudentSnapshot, len(studentIDs))}
	order := map[string]int{} // semester id -> position by start date, oldest first
	for i := range sems {
		order[sems[i].ID] = len(sems) - 1 - i
		if sems[i].IsCurrent {
			out.Current = &sems[i]
		}
	}
	if len(studentIDs) == 0 {
		return out, nil
	}

	gradeRows, err := s.q.ListGradeRows(ctx, studentIDs)
	if err != nil {
		return nil, fmt.Errorf("load grades: %w", err)
	}
	byOffering := map[string]*OfferingRow{} // key: student|offering
	for _, r := range gradeRows {
		snap := out.snapshot(r.StudentID)
		key := r.StudentID + "|" + r.OfferingID
		row, ok := byOffering[key]
		if !ok {
			row = &OfferingRow{
				OfferingID: r.OfferingID, SemesterID: r.SemesterID, SubjectCode: r.SubjectCode,
				SubjectName: r.SubjectName, TeacherName: r.TeacherName, Credits: int(r.Credits),
			}
			byOffering[key] = row
			snap.Offerings = append(snap.Offerings, row)
		}
		switch r.Kind {
		case "RK1":
			row.RK1 = r.Score
		case "RK2":
			row.RK2 = r.Score
		case "EXAM":
			row.Exam = r.Score
		}
	}

	attRows, err := s.q.ListAttendanceCounts(ctx, studentIDs)
	if err != nil {
		return nil, fmt.Errorf("load attendance: %w", err)
	}
	for _, r := range attRows {
		row := byOffering[r.StudentID+"|"+r.OfferingID]
		if row == nil {
			continue // attendance of an offering outside the student's group: not shown
		}
		n := int(r.N)
		switch r.Status {
		case "PRESENT":
			row.Counts.Present += n
		case "LATE":
			row.Counts.Late += n
		case "ABSENT":
			row.Counts.Absent += n
		case "EXCUSED":
			row.Counts.Excused += n
		}
	}

	achRows, err := s.q.ListAchievementTotals(ctx, studentIDs)
	if err != nil {
		return nil, fmt.Errorf("load achievements: %w", err)
	}
	for _, r := range achRows {
		snap := out.snapshot(r.StudentID)
		snap.Approved, snap.Pending, snap.Points = int(r.Approved), int(r.Pending), int(r.Points)
	}

	for _, id := range studentIDs {
		out.snapshot(id).finish(cfg, out.Current, order)
	}
	if cfg.RiskMethod == string(RiskMethodML) && out.Current != nil {
		if err := s.applyML(ctx, out, studentIDs); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (sn *Snapshots) snapshot(id string) *StudentSnapshot {
	s, ok := sn.ByStudent[id]
	if !ok {
		s = &StudentSnapshot{StudentID: id}
		sn.ByStudent[id] = s
	}
	return s
}

// finish derives totals, GPA, attendance and risk from the loaded rows.
func (s *StudentSnapshot) finish(cfg PerfConfig, current *Semester, order map[string]int) {
	sort.SliceStable(s.Offerings, func(i, j int) bool {
		a, b := s.Offerings[i], s.Offerings[j]
		if order[a.SemesterID] != order[b.SemesterID] {
			return order[a.SemesterID] < order[b.SemesterID]
		}
		return a.SubjectName < b.SubjectName
	})
	for _, o := range s.Offerings {
		if t := domain.Total(o.RK1, o.RK2, o.Exam, cfg.Weights); t != nil {
			o.Total = t
			if letter, points, ok := cfg.Scale.Lookup(*t); ok {
				o.Letter, o.Points = &letter, &points
				s.Completed = append(s.Completed, domain.Completed{
					Subject: o.SubjectName, Semester: o.SemesterID, Credits: o.Credits, Total: *t, Points: points,
				})
			}
		}
		s.Attendance = s.Attendance.Add(o.Counts)
		if current != nil && o.SemesterID == current.ID {
			s.CurrentAttendance = s.CurrentAttendance.Add(o.Counts)
		}
	}
	s.GPA = domain.GPA(s.Completed)

	// attendance for risk: the current semester, all-time when it has no records at all
	counts := s.CurrentAttendance
	if counts.Sum() == 0 {
		counts = s.Attendance
	}
	s.AttendanceRate = domain.AttendanceRate(counts)

	s.Risk = domain.AssessRisk(s.GPA, s.AttendanceRate, domain.Debts(s.Completed, cfg.Risk.DebtBelow), cfg.Risk)
	s.RulesRisk, s.Method = s.Risk, RiskMethodRules
}

// RiskDTO is the API form of the effective risk. Reasons stay the factual rule codes under both methods.
func (s *StudentSnapshot) RiskDTO() RiskDTO {
	d := rulesRisk(s.Risk.Level, s.Risk.Score, s.Risk.Reasons)
	d.Method, d.Probability = s.Method, s.Probability
	return d
}

// CompletedIn returns the completed offerings of one semester.
func (s *StudentSnapshot) CompletedIn(semesterID string) []domain.Completed {
	var out []domain.Completed
	for _, c := range s.Completed {
		if c.Semester == semesterID {
			out = append(out, c)
		}
	}
	return out
}

// RowsIn returns the offering rows of one semester.
func (s *StudentSnapshot) RowsIn(semesterID string) []*OfferingRow {
	var out []*OfferingRow
	for _, o := range s.Offerings {
		if o.SemesterID == semesterID {
			out = append(out, o)
		}
	}
	return out
}
