package service

import (
	"context"
	"fmt"

	"sps/internal/domain"
	"sps/internal/ml"
	"sps/internal/store"
)

// MLInput is the input of the risk model for one student in one semester, plus the outcome when the
// semester is already finished.
type MLInput struct {
	Snapshot ml.StudentSnapshot
	// Outcome is 1 when the student ended the semester with a new debt or a semester GPA below gpa_low,
	// 0 when not, and nil when the semester has no completed offering of the student yet.
	Outcome *int
}

// MLInputs builds the model input of every student for one semester from a bulk-loaded snapshot set: earlier
// semesters give the GPA history and the debts, the semester itself gives the first midterm marks and the dated
// attendance (the extractor cuts it at the cutoff the caller passes to ml.Extract).
func (s *Performance) MLInputs(ctx context.Context, sn *Snapshots, studentIDs []string, sem Semester) (map[string]MLInput, error) {
	var earlier []Semester // oldest first
	for i := len(sn.Semesters) - 1; i >= 0; i-- {
		if sn.Semesters[i].StartDate.Before(sem.StartDate) {
			earlier = append(earlier, sn.Semesters[i])
		}
	}
	dated := map[string][]ml.AttendanceRecord{}
	if len(studentIDs) > 0 {
		rows, err := s.q.ListAttendanceDates(ctx, store.ListAttendanceDatesParams{Column1: studentIDs, SemesterID: sem.ID})
		if err != nil {
			return nil, fmt.Errorf("load dated attendance: %w", err)
		}
		for _, r := range rows {
			dated[r.StudentID] = append(dated[r.StudentID], ml.AttendanceRecord{Date: r.Date.Time, Status: r.Status})
		}
	}
	out := make(map[string]MLInput, len(studentIDs))
	for _, id := range studentIDs {
		st := sn.ByStudent[id]
		if st == nil {
			continue
		}
		in := ml.StudentSnapshot{Attendance: dated[id], Points: st.Points}
		var history []domain.Completed
		for _, e := range earlier {
			done := st.CompletedIn(e.ID)
			if len(done) == 0 {
				continue
			}
			history = append(history, done...)
			if g := domain.GPA(done); g != nil {
				in.PriorGPAs = append(in.PriorGPAs, *g)
			}
		}
		in.CumGPA = domain.GPA(history)
		in.PriorDebts = len(domain.Debts(history, sn.Cfg.Risk.DebtBelow))
		for _, o := range st.Offerings {
			if o.SemesterID == sem.ID {
				in.RK1 = append(in.RK1, o.RK1)
			}
		}
		res := MLInput{Snapshot: in}
		if done := st.CompletedIn(sem.ID); len(done) > 0 {
			label := 0
			if len(domain.Debts(done, sn.Cfg.Risk.DebtBelow)) > 0 {
				label = 1
			}
			if g := domain.GPA(done); g != nil && *g < sn.Cfg.Risk.GPALow {
				label = 1
			}
			res.Outcome = &label
		}
		out[id] = res
	}
	return out, nil
}
