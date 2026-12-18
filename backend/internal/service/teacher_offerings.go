package service

import (
	"context"
	"math"
	"strconv"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// OfferingSummaryDTO is a card of the teacher's dashboard.
type OfferingSummaryDTO struct {
	ID           string     `json:"id"`
	Subject      SubjectDTO `json:"subject"`
	GroupName    string     `json:"groupName"`
	StudentCount int        `json:"studentCount"`
	AvgTotal     *float64   `json:"avgTotal,omitempty"`
	AtRiskCount  int        `json:"atRiskCount"`
}

// List lists the actor's offerings of a semester (the current one by default).
func (s *Teacher) List(ctx context.Context, a auth.Actor, semesterID string) ([]OfferingSummaryDTO, error) {
	offerings, err := s.Offerings(ctx, a, semesterID)
	if err != nil {
		return nil, err
	}
	out := make([]OfferingSummaryDTO, 0, len(offerings))
	for _, o := range offerings {
		d := OfferingSummaryDTO{ID: o.ID, Subject: SubjectDTO{Code: o.SubjectCode, Name: o.SubjectName, Credits: o.Credits}, GroupName: o.GroupName, StudentCount: len(o.Students)}
		var sum float64
		var graded int
		for _, st := range o.Students {
			if st.Snapshot != nil && st.Snapshot.Risk.Level != domain.RiskLow {
				d.AtRiskCount++
			}
			if st.Row != nil && st.Row.Total != nil {
				graded++
				sum += float64(*st.Row.Total)
			}
		}
		if graded > 0 {
			avg := sum / float64(graded)
			d.AvgTotal = round2(&avg)
		}
		out = append(out, d)
	}
	return out, nil
}

// OfferingHeaderDTO describes one offering.
type OfferingHeaderDTO struct {
	ID           string     `json:"id"`
	Subject      SubjectDTO `json:"subject"`
	GroupName    string     `json:"groupName"`
	SemesterID   string     `json:"semesterId"`
	SemesterName string     `json:"semesterName"`
	StartDate    string     `json:"startDate"`
	EndDate      string     `json:"endDate"`
}

// OfferingStudentDTO is a row of the gradebook and of the students tab.
type OfferingStudentDTO struct {
	StudentID      string   `json:"studentId"`
	FullName       string   `json:"fullName"`
	RK1            *float64 `json:"rk1,omitempty"`
	RK2            *float64 `json:"rk2,omitempty"`
	Exam           *float64 `json:"exam,omitempty"`
	Total          *int     `json:"total,omitempty"`
	Letter         *string  `json:"letter,omitempty"`
	AttendanceRate *float64 `json:"attendanceRate,omitempty"`
	Risk           RiskDTO  `json:"risk"`
}

// OfferingDetailDTO is GET /teacher/offerings/{id}.
type OfferingDetailDTO struct {
	Offering OfferingHeaderDTO    `json:"offering"`
	Students []OfferingStudentDTO `json:"students"`
}

func detailOf(o TeacherOffering) OfferingDetailDTO {
	out := OfferingDetailDTO{
		Offering: OfferingHeaderDTO{
			ID: o.ID, Subject: SubjectDTO{Code: o.SubjectCode, Name: o.SubjectName, Credits: o.Credits}, GroupName: o.GroupName,
			SemesterID: o.SemesterID, SemesterName: o.SemesterName,
			StartDate: o.SemesterFrom.Format("2006-01-02"), EndDate: o.SemesterTo.Format("2006-01-02"),
		},
		Students: make([]OfferingStudentDTO, 0, len(o.Students)),
	}
	for _, st := range o.Students {
		d := OfferingStudentDTO{StudentID: st.StudentID, FullName: st.FullName, Risk: rulesRisk(domain.RiskLow, 0, nil)}
		if st.Snapshot != nil {
			d.Risk = st.Snapshot.RiskDTO()
			if d.Risk.Reasons == nil {
				d.Risk.Reasons = []string{}
			}
		}
		if st.Row != nil {
			d.RK1, d.RK2, d.Exam, d.Total, d.Letter = st.Row.RK1, st.Row.RK2, st.Row.Exam, st.Row.Total, st.Row.Letter
			d.AttendanceRate = round2(domain.AttendanceRate(st.Row.Counts))
		}
		out.Students = append(out.Students, d)
	}
	return out
}

// Detail returns one own offering with the computed numbers of its students.
func (s *Teacher) Detail(ctx context.Context, a auth.Actor, id string) (OfferingDetailDTO, error) {
	o, err := s.Offering(ctx, a, id)
	if err != nil {
		return OfferingDetailDTO{}, err
	}
	return detailOf(o), nil
}

// GradeCell is one change of the gradebook: Score nil deletes the grade.
type GradeCell struct {
	StudentID string   `json:"studentId" validate:"required,uuid"`
	Kind      string   `json:"kind" validate:"required,oneof=RK1 RK2 EXAM"`
	Score     *float64 `json:"score" validate:"omitempty,min=0,max=100"`
}

// GradesInput is the body of PUT /teacher/offerings/{id}/grades.
type GradesInput struct {
	Items []GradeCell `json:"items" validate:"required,min=1,max=500,dive"`
}

// SaveGrades applies all changes in one transaction and returns the refreshed offering: the totals
// and letters come from the server, never from the browser.
func (s *Teacher) SaveGrades(ctx context.Context, a auth.Actor, id string, in GradesInput) (OfferingDetailDTO, error) {
	o, students, err := s.roster(ctx, a, id)
	if err != nil {
		return OfferingDetailDTO{}, err
	}
	members := map[string]bool{}
	for _, st := range students {
		members[st.StudentID] = true
	}
	fields := map[string]string{}
	seen := map[string]bool{}
	for i, c := range in.Items {
		if !members[c.StudentID] {
			fields[itemPath(i, "studentId")] = "invalid" // a student of another group
		}
		if key := c.StudentID + "|" + c.Kind; seen[key] {
			fields[itemPath(i, "kind")] = "invalid" // the same cell twice in one request
		} else {
			seen[key] = true
		}
		if c.Score != nil && *c.Score != math.Trunc(*c.Score) {
			fields[itemPath(i, "score")] = "invalid" // scores are integers
		}
	}
	if len(fields) > 0 {
		return OfferingDetailDTO{}, httpx.ErrValidation{Fields: fields}
	}
	ids := itemStudents(in.Items, func(c GradeCell) string { return c.StudentID })
	s.notify.RiskBaseline(ctx, ids)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, c := range in.Items {
			if c.Score == nil {
				if err := q.DeleteGrade(ctx, store.DeleteGradeParams{StudentID: c.StudentID, OfferingID: o.ID, TeacherID: a.UserID, Kind: store.GradeKind(c.Kind)}); err != nil {
					return err
				}
				continue
			}
			if err := q.UpsertGrade(ctx, store.UpsertGradeParams{StudentID: c.StudentID, OfferingID: o.ID, TeacherID: a.UserID, Kind: store.GradeKind(c.Kind), Score: *c.Score}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return OfferingDetailDTO{}, err
	}
	s.notify.RiskCheck(ctx, ids)
	return s.Detail(ctx, a, id)
}

// itemStudents lists the distinct student ids of the items of a request.
func itemStudents[T any](items []T, id func(T) string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		if s := id(it); !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func itemPath(i int, field string) string { return "items[" + strconv.Itoa(i) + "]." + field }
