package service

import (
	"context"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// OfferingInput is the body of POST and PATCH /dean/offerings.
type OfferingInput struct {
	SubjectID  string `json:"subjectId" validate:"required,uuid"`
	GroupID    string `json:"groupId" validate:"required,uuid"`
	TeacherID  string `json:"teacherId" validate:"required,uuid"`
	SemesterID string `json:"semesterId" validate:"required,uuid"`
}

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// StructOfferingDTO is an offering of the structure page with the counts that block its deletion.
type StructOfferingDTO struct {
	ID      string `json:"id"`
	Subject struct {
		ID   string `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"subject"`
	Group      refDTO `json:"group"`
	Teacher    refDTO `json:"teacher"`
	Semester   refDTO `json:"semester"`
	Grades     int    `json:"grades"`
	Attendance int    `json:"attendance"`
}

func offeringDTO(r store.StructListOfferingsRow) StructOfferingDTO {
	d := StructOfferingDTO{
		ID: r.ID, Group: refDTO{r.GroupID, r.GroupName}, Teacher: refDTO{r.TeacherID, r.TeacherName},
		Semester: refDTO{r.SemesterID, r.SemesterName}, Grades: int(r.Grades), Attendance: int(r.Attendance),
	}
	d.Subject.ID, d.Subject.Code, d.Subject.Name = r.SubjectID, r.SubjectCode, r.SubjectName
	return d
}

// ListOfferings returns offerings, optionally for one semester and/or one group.
func (s *Structure) ListOfferings(ctx context.Context, a auth.Actor, semesterID, groupID string) ([]StructOfferingDTO, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	rows, err := s.q.StructListOfferings(ctx, store.StructListOfferingsParams{SemesterID: strPtr(semesterID), GroupID: strPtr(groupID)})
	if err != nil {
		return nil, err
	}
	out := make([]StructOfferingDTO, len(rows))
	for i, r := range rows {
		out[i] = offeringDTO(r)
	}
	return out, nil
}

func (s *Structure) offering(ctx context.Context, q *store.Queries, id string) (StructOfferingDTO, error) {
	rows, err := q.StructListOfferings(ctx, store.StructListOfferingsParams{ID: &id})
	if err != nil {
		return StructOfferingDTO{}, err
	}
	if len(rows) == 0 {
		return StructOfferingDTO{}, httpx.ErrNotFound
	}
	return offeringDTO(rows[0]), nil
}

// checkOffering requires every reference to exist and the teacher to have the TEACHER role.
func (s *Structure) checkOffering(ctx context.Context, in OfferingInput) error {
	r, err := s.q.StructRefExists(ctx, store.StructRefExistsParams{SubjectID: in.SubjectID, GroupID: in.GroupID, SemesterID: in.SemesterID, TeacherID: in.TeacherID})
	if err != nil {
		return err
	}
	fields := map[string]string{}
	if r.Subjects == 0 {
		fields["subjectId"] = "invalid"
	}
	if r.Groups == 0 {
		fields["groupId"] = "invalid"
	}
	if r.Semesters == 0 {
		fields["semesterId"] = "invalid"
	}
	if r.TeacherRole != string(auth.RoleTeacher) {
		fields["teacherId"] = "invalid"
	}
	if len(fields) > 0 {
		return httpx.ErrValidation{Fields: fields}
	}
	return nil
}

func (s *Structure) CreateOffering(ctx context.Context, a auth.Actor, in OfferingInput) (StructOfferingDTO, error) {
	if err := requireDean(a); err != nil {
		return StructOfferingDTO{}, err
	}
	if err := s.checkOffering(ctx, in); err != nil {
		return StructOfferingDTO{}, err
	}
	id, err := s.q.StructInsertOffering(ctx, store.StructInsertOfferingParams{SubjectID: in.SubjectID, GroupID: in.GroupID, TeacherID: in.TeacherID, SemesterID: in.SemesterID})
	if isUnique(err) {
		return StructOfferingDTO{}, httpx.ErrConflict
	}
	if err != nil {
		return StructOfferingDTO{}, err
	}
	return s.offering(ctx, s.q, id)
}

func (s *Structure) UpdateOffering(ctx context.Context, a auth.Actor, id string, in OfferingInput) (StructOfferingDTO, error) {
	if err := requireDean(a); err != nil {
		return StructOfferingDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return StructOfferingDTO{}, httpx.ErrNotFound
	}
	if err := s.checkOffering(ctx, in); err != nil {
		return StructOfferingDTO{}, err
	}
	cur, err := s.offering(ctx, s.q, id)
	if err != nil {
		return StructOfferingDTO{}, err
	}
	if cur.Subject.ID != in.SubjectID || cur.Group.ID != in.GroupID || cur.Semester.ID != in.SemesterID {
		// Grades and attendance belong to the students of the old group: re-pointing would orphan them.
		if err := httpx.Blocked(map[string]int{"grades": cur.Grades, "attendance": cur.Attendance}); err != nil {
			return StructOfferingDTO{}, err
		}
	}
	var n int64
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if cur.Group.ID != in.GroupID || cur.Teacher.ID != in.TeacherID || cur.Semester.ID != in.SemesterID {
			// Lessons were checked against the old group, teacher and semester: moving the offering could make
			// them collide with others, so the dean removes them first. The lock keeps a lesson from being added
			// between the count and the update.
			if err := q.ScheduleLock(ctx); err != nil {
				return err
			}
			slots, err := q.ScheduleCountByOffering(ctx, id)
			if err != nil {
				return err
			}
			if err := httpx.Blocked(map[string]int{"schedule": int(slots)}); err != nil {
				return err
			}
		}
		var err error
		n, err = q.StructUpdateOffering(ctx, store.StructUpdateOfferingParams{ID: id, SubjectID: in.SubjectID, GroupID: in.GroupID, TeacherID: in.TeacherID, SemesterID: in.SemesterID})
		return err
	})
	if isUnique(err) {
		return StructOfferingDTO{}, httpx.ErrConflict
	}
	if err != nil {
		return StructOfferingDTO{}, err
	}
	if n == 0 {
		return StructOfferingDTO{}, httpx.ErrNotFound
	}
	return s.offering(ctx, s.q, id)
}

func (s *Structure) DeleteOffering(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		o, err := s.offering(ctx, q, id)
		if err != nil {
			return err
		}
		if err := httpx.Blocked(map[string]int{"grades": o.Grades, "attendance": o.Attendance}); err != nil {
			return err
		}
		_, err = q.StructDeleteOffering(ctx, id)
		return raced(err)
	})
}
