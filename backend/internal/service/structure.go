package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Structure is the dean's CRUD of groups, subjects and semesters (docs/api.md#dean).
// Deleting something that still has children answers 409 with the blocking counts.
type Structure struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewStructure(pool *pgxpool.Pool, q *store.Queries) *Structure {
	return &Structure{pool: pool, q: q}
}

// GroupInput is the body of POST and PATCH /dean/groups. The faculty is the only one of the installation.
type GroupInput struct {
	Name      string `json:"name" validate:"required,max=40"`
	Course    int    `json:"course" validate:"required,min=1,max=4"`
	AdvisorID string `json:"advisorId" validate:"omitempty,uuid"`
}

// SubjectInput is the body of POST and PATCH /dean/subjects.
type SubjectInput struct {
	Code    string `json:"code" validate:"required,max=20"`
	Name    string `json:"name" validate:"required,max=160"`
	Credits int    `json:"credits" validate:"required,min=1,max=10"`
}

// SemesterInput is the body of POST and PATCH /dean/semesters. isCurrent=true switches the current semester.
type SemesterInput struct {
	Name      string `json:"name" validate:"required,max=60"`
	StartDate string `json:"startDate" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"endDate" validate:"required,datetime=2006-01-02"`
	IsCurrent bool   `json:"isCurrent"`
}

// StructSubjectDTO is a subject with the number of offerings that use it.
type StructSubjectDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Credits   int    `json:"credits"`
	Offerings int    `json:"offerings"`
}

// StructSemesterDTO is a semester of the structure page.
type StructSemesterDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	IsCurrent bool   `json:"isCurrent"`
	Offerings int    `json:"offerings"`
}

func trimmed(s string) string { return strings.TrimSpace(s) }

// blank rejects values that are empty after trimming (the validator runs before the trim): pairs are field, value.
func blank(pairs ...string) error {
	fields := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if strings.TrimSpace(pairs[i+1]) == "" {
			fields[pairs[i]] = "required"
		}
	}
	if len(fields) > 0 {
		return httpx.ErrValidation{Fields: fields}
	}
	return nil
}

// isFKViolation reports a foreign-key violation (a row appeared between the blockers check and the delete).
func isFKViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23503"
}

// raced maps a constraint violation that a concurrent request caused to 409 instead of 500.
func raced(err error) error {
	if isUnique(err) || isFKViolation(err) {
		return httpx.ErrConflict
	}
	return err
}

// ---- groups ----

func (s *Structure) group(ctx context.Context, id string) (DeanGroupRow, error) {
	g, err := s.q.StructGetGroup(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeanGroupRow{}, httpx.ErrNotFound
	}
	if err != nil {
		return DeanGroupRow{}, err
	}
	return DeanGroupRow{ID: g.ID, Name: g.Name, Course: int(g.Course), AdvisorID: g.AdvisorID, AdvisorName: g.AdvisorName, Students: int(g.Students)}, nil
}

// advisor checks that the id names a user with the ADVISOR role.
func (s *Structure) advisor(ctx context.Context, id string) (*string, error) {
	if id == "" {
		return nil, nil
	}
	role, err := s.q.StructUserRole(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && role != store.UserRoleADVISOR) {
		return nil, httpx.ErrValidation{Fields: map[string]string{"advisorId": "invalid"}}
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (s *Structure) CreateGroup(ctx context.Context, a auth.Actor, in GroupInput) (DeanGroupRow, error) {
	if err := requireDean(a); err != nil {
		return DeanGroupRow{}, err
	}
	if err := blank("name", in.Name); err != nil {
		return DeanGroupRow{}, err
	}
	adv, err := s.advisor(ctx, in.AdvisorID)
	if err != nil {
		return DeanGroupRow{}, err
	}
	faculty, err := s.q.StructFirstFaculty(ctx)
	if err != nil {
		return DeanGroupRow{}, err
	}
	id, err := s.q.StructInsertGroup(ctx, store.StructInsertGroupParams{Name: trimmed(in.Name), FacultyID: faculty, Course: int32(in.Course), AdvisorID: adv})
	if isUnique(err) {
		return DeanGroupRow{}, httpx.ErrConflict
	}
	if err != nil {
		return DeanGroupRow{}, err
	}
	return s.group(ctx, id)
}

func (s *Structure) UpdateGroup(ctx context.Context, a auth.Actor, id string, in GroupInput) (DeanGroupRow, error) {
	if err := requireDean(a); err != nil {
		return DeanGroupRow{}, err
	}
	if err := blank("name", in.Name); err != nil {
		return DeanGroupRow{}, err
	}
	if !httpx.IsUUID(id) {
		return DeanGroupRow{}, httpx.ErrNotFound
	}
	adv, err := s.advisor(ctx, in.AdvisorID)
	if err != nil {
		return DeanGroupRow{}, err
	}
	n, err := s.q.StructUpdateGroup(ctx, store.StructUpdateGroupParams{ID: id, Name: trimmed(in.Name), Course: int32(in.Course), AdvisorID: adv})
	if isUnique(err) {
		return DeanGroupRow{}, httpx.ErrConflict
	}
	if err != nil {
		return DeanGroupRow{}, err
	}
	if n == 0 {
		return DeanGroupRow{}, httpx.ErrNotFound
	}
	return s.group(ctx, id)
}

func (s *Structure) DeleteGroup(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.StructGetGroup(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound
		} else if err != nil {
			return err
		}
		c, err := q.StructGroupChildren(ctx, id)
		if err != nil {
			return err
		}
		if err := httpx.Blocked(map[string]int{"students": int(c.Students), "offerings": int(c.Offerings)}); err != nil {
			return err
		}
		_, err = q.StructDeleteGroup(ctx, id)
		return raced(err)
	})
}

// ---- subjects ----

func (s *Structure) ListSubjects(ctx context.Context, a auth.Actor) ([]StructSubjectDTO, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	rows, err := s.q.StructListSubjects(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]StructSubjectDTO, len(rows))
	for i, r := range rows {
		out[i] = StructSubjectDTO{ID: r.ID, Code: r.Code, Name: r.Name, Credits: int(r.Credits), Offerings: int(r.Offerings)}
	}
	return out, nil
}

func (s *Structure) subject(ctx context.Context, id string) (StructSubjectDTO, error) {
	r, err := s.q.StructGetSubject(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return StructSubjectDTO{}, httpx.ErrNotFound
	}
	if err != nil {
		return StructSubjectDTO{}, err
	}
	return StructSubjectDTO{ID: r.ID, Code: r.Code, Name: r.Name, Credits: int(r.Credits), Offerings: int(r.Offerings)}, nil
}

func (s *Structure) CreateSubject(ctx context.Context, a auth.Actor, in SubjectInput) (StructSubjectDTO, error) {
	if err := requireDean(a); err != nil {
		return StructSubjectDTO{}, err
	}
	if err := blank("code", in.Code, "name", in.Name); err != nil {
		return StructSubjectDTO{}, err
	}
	id, err := s.q.StructInsertSubject(ctx, store.StructInsertSubjectParams{Code: trimmed(in.Code), Name: trimmed(in.Name), Credits: int32(in.Credits)})
	if isUnique(err) {
		return StructSubjectDTO{}, httpx.ErrConflict
	}
	if err != nil {
		return StructSubjectDTO{}, err
	}
	return s.subject(ctx, id)
}

func (s *Structure) UpdateSubject(ctx context.Context, a auth.Actor, id string, in SubjectInput) (StructSubjectDTO, error) {
	if err := requireDean(a); err != nil {
		return StructSubjectDTO{}, err
	}
	if err := blank("code", in.Code, "name", in.Name); err != nil {
		return StructSubjectDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return StructSubjectDTO{}, httpx.ErrNotFound
	}
	n, err := s.q.StructUpdateSubject(ctx, store.StructUpdateSubjectParams{ID: id, Code: trimmed(in.Code), Name: trimmed(in.Name), Credits: int32(in.Credits)})
	if isUnique(err) {
		return StructSubjectDTO{}, httpx.ErrConflict
	}
	if err != nil {
		return StructSubjectDTO{}, err
	}
	if n == 0 {
		return StructSubjectDTO{}, httpx.ErrNotFound
	}
	return s.subject(ctx, id)
}

func (s *Structure) DeleteSubject(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		sub, err := q.StructGetSubject(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := httpx.Blocked(map[string]int{"offerings": int(sub.Offerings)}); err != nil {
			return err
		}
		_, err = q.StructDeleteSubject(ctx, id)
		return raced(err)
	})
}

// ---- semesters ----

func (s *Structure) semester(ctx context.Context, q *store.Queries, id string) (StructSemesterDTO, error) {
	r, err := q.StructGetSemester(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return StructSemesterDTO{}, httpx.ErrNotFound
	}
	if err != nil {
		return StructSemesterDTO{}, err
	}
	return StructSemesterDTO{ID: r.ID, Name: r.Name, StartDate: dateStr(r.StartDate), EndDate: dateStr(r.EndDate), IsCurrent: r.IsCurrent, Offerings: int(r.Offerings)}, nil
}

// semesterDates parses the dates and requires end after start.
func semesterDates(in SemesterInput) (start, end time.Time, err error) {
	fields := map[string]string{}
	if start, err = time.Parse("2006-01-02", in.StartDate); err != nil {
		fields["startDate"] = "invalid"
	}
	if end, err = time.Parse("2006-01-02", in.EndDate); err != nil {
		fields["endDate"] = "invalid"
	}
	if len(fields) == 0 && !end.After(start) {
		fields["endDate"] = "out_of_range"
	}
	if len(fields) > 0 {
		return start, end, httpx.ErrValidation{Fields: fields}
	}
	return start, end, nil
}

func (s *Structure) CreateSemester(ctx context.Context, a auth.Actor, in SemesterInput) (StructSemesterDTO, error) {
	if err := requireDean(a); err != nil {
		return StructSemesterDTO{}, err
	}
	if err := blank("name", in.Name); err != nil {
		return StructSemesterDTO{}, err
	}
	start, end, err := semesterDates(in)
	if err != nil {
		return StructSemesterDTO{}, err
	}
	var out StructSemesterDTO
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		id, err := q.StructInsertSemester(ctx, store.StructInsertSemesterParams{Name: trimmed(in.Name), StartDate: pgDate(start), EndDate: pgDate(end)})
		if err != nil {
			return err
		}
		if in.IsCurrent {
			if err := q.StructClearCurrentSemester(ctx, id); err != nil {
				return err
			}
			if err := q.StructSetCurrentSemester(ctx, id); err != nil {
				return err
			}
		}
		out, err = s.semester(ctx, q, id)
		return err
	})
	return out, raced(err)
}

// UpdateSemester edits a semester. Making it current moves the flag in the same transaction; clearing the flag
// of the current semester is refused, because exactly one semester is current: make another one current instead.
func (s *Structure) UpdateSemester(ctx context.Context, a auth.Actor, id string, in SemesterInput) (StructSemesterDTO, error) {
	if err := requireDean(a); err != nil {
		return StructSemesterDTO{}, err
	}
	if err := blank("name", in.Name); err != nil {
		return StructSemesterDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return StructSemesterDTO{}, httpx.ErrNotFound
	}
	start, end, err := semesterDates(in)
	if err != nil {
		return StructSemesterDTO{}, err
	}
	var out StructSemesterDTO
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		cur, err := s.semester(ctx, q, id)
		if err != nil {
			return err
		}
		if cur.IsCurrent && !in.IsCurrent {
			return httpx.ErrValidation{Fields: map[string]string{"isCurrent": "invalid"}}
		}
		if _, err := q.StructUpdateSemester(ctx, store.StructUpdateSemesterParams{ID: id, Name: trimmed(in.Name), StartDate: pgDate(start), EndDate: pgDate(end)}); err != nil {
			return err
		}
		if in.IsCurrent && !cur.IsCurrent {
			if err := q.StructClearCurrentSemester(ctx, id); err != nil {
				return err
			}
			if err := q.StructSetCurrentSemester(ctx, id); err != nil {
				return err
			}
		}
		out, err = s.semester(ctx, q, id)
		return err
	})
	return out, raced(err)
}

func (s *Structure) DeleteSemester(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		cur, err := s.semester(ctx, q, id)
		if err != nil {
			return err
		}
		blockers := map[string]int{"offerings": cur.Offerings}
		if cur.IsCurrent {
			blockers["current"] = 1
		}
		if err := httpx.Blocked(blockers); err != nil {
			return err
		}
		_, err = q.StructDeleteSemester(ctx, id)
		return raced(err)
	})
}
