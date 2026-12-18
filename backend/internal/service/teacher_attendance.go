package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// dateLayout is the API format of dates.
const dateLayout = "2006-01-02"

// AttendanceItemDTO is a student with the status of the chosen day (absent from the response when not marked).
type AttendanceItemDTO struct {
	StudentID string  `json:"studentId"`
	FullName  string  `json:"fullName"`
	Status    *string `json:"status,omitempty"`
}

// AttendanceDayDTO is GET /teacher/offerings/{id}/attendance.
type AttendanceDayDTO struct {
	Date      string              `json:"date"`
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Items     []AttendanceItemDTO `json:"items"`
}

// AttendanceCell is one mark of PUT /teacher/offerings/{id}/attendance.
type AttendanceCell struct {
	StudentID string `json:"studentId" validate:"required,uuid"`
	Status    string `json:"status" validate:"required,oneof=PRESENT ABSENT LATE EXCUSED"`
}

// AttendanceInput is the body of PUT /teacher/offerings/{id}/attendance.
type AttendanceInput struct {
	Date  string           `json:"date" validate:"required,datetime=2006-01-02"`
	Items []AttendanceCell `json:"items" validate:"required,min=1,max=200,dive"`
}

// roster is the header and the students of an own offering, without computing snapshots.
func (s *Teacher) roster(ctx context.Context, a auth.Actor, id string) (store.GetTeacherOfferingRow, []store.ListStudentsOfGroupsRow, error) {
	if err := requireTeacher(a); err != nil {
		return store.GetTeacherOfferingRow{}, nil, err
	}
	if !httpx.IsUUID(id) {
		return store.GetTeacherOfferingRow{}, nil, httpx.ErrNotFound
	}
	o, err := s.q.GetTeacherOffering(ctx, store.GetTeacherOfferingParams{ID: id, TeacherID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return o, nil, httpx.ErrNotFound
	}
	if err != nil {
		return o, nil, err
	}
	students, err := s.q.ListStudentsOfGroups(ctx, []string{o.GroupID})
	return o, students, err
}

// Attendance returns the students of an own offering with their marks of one day. An empty date means
// today (inside the semester: before it starts the first day, after it ends the last day).
func (s *Teacher) Attendance(ctx context.Context, a auth.Actor, id, date string) (AttendanceDayDTO, error) {
	o, students, err := s.roster(ctx, a, id)
	if err != nil {
		return AttendanceDayDTO{}, err
	}
	day := s.now().UTC().Truncate(24 * time.Hour)
	if date != "" {
		if day, err = time.Parse(dateLayout, date); err != nil {
			return AttendanceDayDTO{}, httpx.ErrValidation{Fields: map[string]string{"date": "invalid"}}
		}
	} else {
		day = clampDay(day, o.SemesterStart.Time, o.SemesterEnd.Time)
	}
	marks, err := s.q.ListOfferingAttendanceOn(ctx, store.ListOfferingAttendanceOnParams{OfferingID: o.ID, Date: pgDate(day)})
	if err != nil {
		return AttendanceDayDTO{}, err
	}
	byStudent := make(map[string]string, len(marks))
	for _, m := range marks {
		byStudent[m.StudentID] = m.Status
	}
	out := AttendanceDayDTO{Date: day.Format(dateLayout), StartDate: o.SemesterStart.Time.Format(dateLayout), EndDate: o.SemesterEnd.Time.Format(dateLayout), Items: make([]AttendanceItemDTO, 0, len(students))}
	for _, st := range students {
		item := AttendanceItemDTO{StudentID: st.StudentID, FullName: st.FullName}
		if v, ok := byStudent[st.StudentID]; ok {
			item.Status = &v
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func clampDay(day, from, to time.Time) time.Time {
	if day.Before(from) {
		return from
	}
	if day.After(to) {
		return to
	}
	return day
}

// SaveAttendance upserts the marks of one day (one row per student and day) and returns the day.
// The date must lie inside the semester and not in the future (one day of tolerance for time zones east of UTC).
func (s *Teacher) SaveAttendance(ctx context.Context, a auth.Actor, id string, in AttendanceInput) (AttendanceDayDTO, error) {
	o, students, err := s.roster(ctx, a, id)
	if err != nil {
		return AttendanceDayDTO{}, err
	}
	day, err := time.Parse(dateLayout, in.Date)
	if err != nil {
		return AttendanceDayDTO{}, httpx.ErrValidation{Fields: map[string]string{"date": "invalid"}}
	}
	if day.After(s.now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)) ||
		day.Before(o.SemesterStart.Time) || day.After(o.SemesterEnd.Time) {
		return AttendanceDayDTO{}, httpx.ErrValidation{Fields: map[string]string{"date": "out_of_range"}}
	}
	members := make(map[string]bool, len(students))
	for _, st := range students {
		members[st.StudentID] = true
	}
	fields := map[string]string{}
	seen := map[string]bool{}
	for i, c := range in.Items {
		if !members[c.StudentID] || seen[c.StudentID] {
			fields[itemPath(i, "studentId")] = "invalid" // not in the group, or marked twice in one request
		}
		seen[c.StudentID] = true
	}
	if len(fields) > 0 {
		return AttendanceDayDTO{}, httpx.ErrValidation{Fields: fields}
	}
	ids := itemStudents(in.Items, func(c AttendanceCell) string { return c.StudentID })
	s.notify.RiskBaseline(ctx, ids)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, c := range in.Items {
			if err := q.UpsertAttendance(ctx, store.UpsertAttendanceParams{StudentID: c.StudentID, OfferingID: o.ID, TeacherID: a.UserID, Date: pgDate(day), Status: store.AttendanceStatus(c.Status)}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return AttendanceDayDTO{}, err
	}
	s.notify.RiskCheck(ctx, ids)
	return s.Attendance(ctx, a, id, in.Date)
}
