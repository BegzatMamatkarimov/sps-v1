package service

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Schedule is the weekly timetable: the dean edits slots, a student or a teacher reads their own week.
type Schedule struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

func NewSchedule(pool *pgxpool.Pool, q *store.Queries, now func() time.Time) *Schedule {
	if now == nil {
		now = time.Now
	}
	return &Schedule{pool: pool, q: q, now: now}
}

// SlotInput is the body of POST and PATCH /dean/schedule.
type SlotInput struct {
	OfferingID string `json:"offeringId" validate:"required,uuid"`
	Weekday    int    `json:"weekday" validate:"gte=1,lte=6"`
	StartsAt   string `json:"startsAt" validate:"required"`
	EndsAt     string `json:"endsAt" validate:"required"`
	Room       string `json:"room" validate:"max=40"`
}

// SlotDTO is one lesson of the weekly pattern. `date` is set only in a week view (GET /schedule/me).
type SlotDTO struct {
	ID      string `json:"id"`
	Subject struct {
		ID   string `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"subject"`
	Group      *refDTO `json:"group,omitempty"`
	Teacher    refDTO  `json:"teacher"`
	OfferingID string  `json:"offeringId"`
	Weekday    int     `json:"weekday"`
	StartsAt   string  `json:"startsAt"`
	EndsAt     string  `json:"endsAt"`
	Room       *string `json:"room"`
	Date       string  `json:"date,omitempty"`
}

func slotDTO(r store.ScheduleListRow) SlotDTO {
	d := SlotDTO{
		ID: r.ID, OfferingID: r.OfferingID, Weekday: int(r.Weekday), StartsAt: r.StartsAt, EndsAt: r.EndsAt, Room: r.Room,
		Group: &refDTO{r.GroupID, r.GroupName}, Teacher: refDTO{r.TeacherID, r.TeacherName},
	}
	d.Subject.ID, d.Subject.Code, d.Subject.Name = r.SubjectID, r.SubjectCode, r.SubjectName
	return d
}

// WeekDTO is the answer of GET /schedule/me.
type WeekDTO struct {
	WeekStart string    `json:"weekStart"`
	Items     []SlotDTO `json:"items"`
}

// parseClock reads "HH:MM" (24 h) as a time of day.
func parseClock(s string) (pgtype.Time, bool) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return pgtype.Time{}, false
	}
	return pgtype.Time{Microseconds: int64(t.Hour()*60+t.Minute()) * 60 * 1_000_000, Valid: true}, true
}

// List is GET /dean/schedule: the slots of the current semester (or ?semesterId), for a group or a teacher.
func (s *Schedule) List(ctx context.Context, a auth.Actor, groupID, teacherID, semesterID string) ([]SlotDTO, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	rows, err := s.q.ScheduleList(ctx, store.ScheduleListParams{GroupID: nilIfEmpty(groupID), TeacherID: nilIfEmpty(teacherID), SemesterID: nilIfEmpty(semesterID)})
	if err != nil {
		return nil, err
	}
	return slotDTOs(rows), nil
}

func slotDTOs(rows []store.ScheduleListRow) []SlotDTO {
	out := make([]SlotDTO, len(rows))
	for i, r := range rows {
		out[i] = slotDTO(r)
	}
	return out
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// check validates the times and the offering and returns the parsed times.
func (s *Schedule) check(ctx context.Context, q *store.Queries, in SlotInput) (starts, ends pgtype.Time, err error) {
	fields := map[string]string{}
	starts, okS := parseClock(in.StartsAt)
	ends, okE := parseClock(in.EndsAt)
	if !okS {
		fields["startsAt"] = "invalid"
	}
	if !okE {
		fields["endsAt"] = "invalid"
	}
	if okS && okE && ends.Microseconds <= starts.Microseconds {
		fields["endsAt"] = "out_of_range"
	}
	if _, e := q.ScheduleOffering(ctx, in.OfferingID); e != nil {
		if e != pgx.ErrNoRows {
			return starts, ends, e
		}
		fields["offeringId"] = "invalid"
	}
	if len(fields) > 0 {
		return starts, ends, httpx.ErrValidation{Fields: fields}
	}
	return starts, ends, nil
}

// write runs the overlap check and the write in one transaction under an advisory lock, so two dean
// requests cannot both pass the check and then both insert.
func (s *Schedule) write(ctx context.Context, in SlotInput, selfID string, fn func(q *store.Queries, starts, ends pgtype.Time) (string, error)) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.ScheduleLock(ctx); err != nil {
			return err
		}
		starts, ends, err := s.check(ctx, q, in)
		if err != nil {
			return err
		}
		o, err := q.ScheduleOverlaps(ctx, store.ScheduleOverlapsParams{
			Room: in.Room, OfferingID: in.OfferingID, Weekday: int32(in.Weekday), StartsAt: starts, EndsAt: ends, SelfID: selfID,
		})
		if err != nil {
			return err
		}
		if err := httpx.Blocked(map[string]int{"group": int(o.SameGroup), "teacher": int(o.SameTeacher), "room": int(o.SameRoom)}); err != nil {
			return err
		}
		id, err = fn(q, starts, ends)
		return err
	})
	return id, err
}

const noSlot = "00000000-0000-0000-0000-000000000000" // "no other slot to ignore" in the overlap query

func (s *Schedule) Create(ctx context.Context, a auth.Actor, in SlotInput) (SlotDTO, error) {
	if err := requireDean(a); err != nil {
		return SlotDTO{}, err
	}
	id, err := s.write(ctx, in, noSlot, func(q *store.Queries, starts, ends pgtype.Time) (string, error) {
		return q.ScheduleInsert(ctx, store.ScheduleInsertParams{OfferingID: in.OfferingID, Weekday: int16(in.Weekday), Column3: starts, Column4: ends, Column5: in.Room})
	})
	if err != nil {
		return SlotDTO{}, err
	}
	return s.one(ctx, id)
}

func (s *Schedule) Update(ctx context.Context, a auth.Actor, id string, in SlotInput) (SlotDTO, error) {
	if err := requireDean(a); err != nil {
		return SlotDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return SlotDTO{}, httpx.ErrNotFound
	}
	if _, err := s.one(ctx, id); err != nil {
		return SlotDTO{}, err
	}
	_, err := s.write(ctx, in, id, func(q *store.Queries, starts, ends pgtype.Time) (string, error) {
		n, err := q.ScheduleUpdate(ctx, store.ScheduleUpdateParams{ID: id, OfferingID: in.OfferingID, Weekday: int16(in.Weekday), Column4: starts, Column5: ends, Column6: in.Room})
		if err == nil && n == 0 {
			err = httpx.ErrNotFound
		}
		return id, err
	})
	if err != nil {
		return SlotDTO{}, err
	}
	return s.one(ctx, id)
}

func (s *Schedule) Delete(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	n, err := s.q.ScheduleDelete(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

// one reads a slot of any semester by id.
func (s *Schedule) one(ctx context.Context, id string) (SlotDTO, error) {
	rows, err := s.q.ScheduleList(ctx, store.ScheduleListParams{ID: &id})
	if err != nil {
		return SlotDTO{}, err
	}
	if len(rows) == 0 {
		return SlotDTO{}, httpx.ErrNotFound
	}
	return slotDTO(rows[0]), nil
}

// Me is GET /schedule/me?weekStart: the week of the caller. A student sees the slots of their group, a teacher
// those of their own offerings; the week is the one that contains weekStart (default: the current week).
func (s *Schedule) Me(ctx context.Context, a auth.Actor, weekStart string) (WeekDTO, error) {
	var params store.ScheduleListParams
	switch a.Role {
	case auth.RoleStudent:
		card, err := s.q.GetUserCard(ctx, a.UserID)
		if err != nil {
			return WeekDTO{}, err
		}
		if card.GroupID == nil {
			monday, err := weekMonday(s.now(), weekStart)
			if err != nil {
				return WeekDTO{}, err
			}
			return WeekDTO{WeekStart: monday.Format("2006-01-02"), Items: []SlotDTO{}}, nil
		}
		params.GroupID = card.GroupID
	case auth.RoleTeacher:
		params.TeacherID = &a.UserID
	default:
		return WeekDTO{}, httpx.ErrForbidden
	}
	monday, err := weekMonday(s.now(), weekStart)
	if err != nil {
		return WeekDTO{}, err
	}
	rows, err := s.q.ScheduleList(ctx, params)
	if err != nil {
		return WeekDTO{}, err
	}
	items := slotDTOs(rows)
	for i := range items {
		items[i].Date = monday.AddDate(0, 0, items[i].Weekday-1).Format("2006-01-02")
	}
	if a.Role == auth.RoleStudent {
		// a student does not need the group on every card
		for i := range items {
			items[i].Group = nil
		}
	}
	return WeekDTO{WeekStart: monday.Format("2006-01-02"), Items: items}, nil
}

// weekMonday is the Monday (UTC midnight) of the week that contains weekStart, or of today's week when it is empty.
func weekMonday(now time.Time, weekStart string) (time.Time, error) {
	day := now.UTC()
	if weekStart != "" {
		d, err := time.Parse("2006-01-02", weekStart)
		if err != nil {
			return time.Time{}, httpx.ErrValidation{Fields: map[string]string{"weekStart": "invalid"}}
		}
		day = d
	}
	monday := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	return monday.AddDate(0, 0, -((int(monday.Weekday()) + 6) % 7)), nil
}
