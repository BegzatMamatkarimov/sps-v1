package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Events is the events catalog: everybody reads, the dean writes (docs/api.md#events).
type Events struct {
	q   *store.Queries
	now func() time.Time

	notify *Notifier
}

// SetNotifier turns on the notice to the students about a new event.
func (s *Events) SetNotifier(n *Notifier) { s.notify = n }

func NewEvents(q *store.Queries, now func() time.Time) *Events {
	if now == nil {
		now = time.Now
	}
	return &Events{q: q, now: now}
}

// EventInput is the body of POST and PATCH /events.
type EventInput struct {
	Type                 string   `json:"type" validate:"required,oneof=HACKATHON OLYMPIAD CONFERENCE OTHER"`
	Title                string   `json:"title" validate:"required,max=160"`
	Description          string   `json:"description" validate:"max=2000"`
	Organizer            string   `json:"organizer" validate:"required,max=160"`
	StartDate            string   `json:"startDate" validate:"required,datetime=2006-01-02"`
	EndDate              string   `json:"endDate" validate:"required,datetime=2006-01-02"`
	RegistrationDeadline string   `json:"registrationDeadline" validate:"omitempty,datetime=2006-01-02"`
	URL                  string   `json:"url" validate:"omitempty,max=300,startswith=https://"`
	Tags                 []string `json:"tags" validate:"max=8,dive,required,max=30"`
	IsOnline             bool     `json:"isOnline"`
	City                 string   `json:"city" validate:"max=100"`
}

// EventDTO is the API shape of an event (docs/api.md#shared-types).
type EventDTO struct {
	ID                   string   `json:"id"`
	Type                 string   `json:"type"`
	Title                string   `json:"title"`
	Description          string   `json:"description"`
	Organizer            string   `json:"organizer"`
	StartDate            string   `json:"startDate"`
	EndDate              string   `json:"endDate"`
	RegistrationDeadline *string  `json:"registrationDeadline,omitempty"`
	URL                  *string  `json:"url,omitempty"`
	Tags                 []string `json:"tags"`
	IsOnline             bool     `json:"isOnline"`
	City                 *string  `json:"city,omitempty"`
}

func dateStr(d pgtype.Date) string { return d.Time.Format("2006-01-02") }

func eventDTO(id, typ, title, description, organizer string, start, end, deadline pgtype.Date, url *string, tags []string, online bool, city *string) EventDTO {
	d := EventDTO{
		ID: id, Type: typ, Title: title, Description: description, Organizer: organizer,
		StartDate: dateStr(start), EndDate: dateStr(end), URL: url, Tags: tags, IsOnline: online, City: city,
	}
	if d.Tags == nil {
		d.Tags = []string{}
	}
	if deadline.Valid {
		s := dateStr(deadline)
		d.RegistrationDeadline = &s
	}
	return d
}

// List returns events; typ and q are optional filters, when is upcoming (default), past or all.
func (s *Events) List(ctx context.Context, typ, when, q string) ([]EventDTO, error) {
	if when == "" {
		when = "upcoming"
	}
	today := s.now().UTC().Truncate(24 * time.Hour)
	rows, err := s.q.ListEvents(ctx, store.ListEventsParams{Type: strPtr(typ), When: when, Today: pgDate(today), Q: strPtr(q)})
	if err != nil {
		return nil, err
	}
	out := make([]EventDTO, len(rows))
	for i, r := range rows {
		out[i] = eventDTO(r.ID, r.Type, r.Title, r.Description, r.Organizer, r.StartDate, r.EndDate, r.RegistrationDeadline, r.Url, r.Tags, r.IsOnline, r.City)
	}
	return out, nil
}

// Get returns one event.
func (s *Events) Get(ctx context.Context, id string) (EventDTO, error) {
	if !httpx.IsUUID(id) {
		return EventDTO{}, httpx.ErrNotFound
	}
	r, err := s.q.GetEvent(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return EventDTO{}, httpx.ErrNotFound
	}
	if err != nil {
		return EventDTO{}, err
	}
	return eventDTO(r.ID, r.Type, r.Title, r.Description, r.Organizer, r.StartDate, r.EndDate, r.RegistrationDeadline, r.Url, r.Tags, r.IsOnline, r.City), nil
}

type eventValues struct {
	start, end time.Time
	deadline   pgtype.Date
	city       *string
}

// check applies the cross-field rules: end ≥ start, deadline ≤ start; an online event has no city.
func checkEvent(in EventInput) (eventValues, error) {
	var v eventValues
	fields := map[string]string{}
	var err error
	if v.start, err = time.Parse("2006-01-02", in.StartDate); err != nil {
		fields["startDate"] = "invalid"
	}
	if v.end, err = time.Parse("2006-01-02", in.EndDate); err != nil {
		fields["endDate"] = "invalid"
	}
	if len(fields) == 0 && v.end.Before(v.start) {
		fields["endDate"] = "out_of_range"
	}
	if in.RegistrationDeadline != "" {
		dl, err := time.Parse("2006-01-02", in.RegistrationDeadline)
		switch {
		case err != nil:
			fields["registrationDeadline"] = "invalid"
		case len(fields) == 0 && dl.After(v.start):
			fields["registrationDeadline"] = "out_of_range"
		default:
			v.deadline = pgDate(dl)
		}
	}
	if len(fields) > 0 {
		return v, httpx.ErrValidation{Fields: fields}
	}
	if !in.IsOnline {
		v.city = strPtr(in.City)
	}
	return v, nil
}

func requireDean(a auth.Actor) error {
	if a.Role != auth.RoleDean {
		return httpx.ErrForbidden
	}
	return nil
}

func tagsOrEmpty(t []string) []string {
	if t == nil {
		return []string{}
	}
	return t
}

// Create adds an event (dean).
func (s *Events) Create(ctx context.Context, a auth.Actor, in EventInput) (EventDTO, error) {
	if err := requireDean(a); err != nil {
		return EventDTO{}, err
	}
	v, err := checkEvent(in)
	if err != nil {
		return EventDTO{}, err
	}
	id, err := s.q.InsertEvent(ctx, store.InsertEventParams{
		Type: store.EventType(in.Type), Title: in.Title, Description: in.Description, Organizer: in.Organizer,
		StartDate: pgDate(v.start), EndDate: pgDate(v.end), RegistrationDeadline: v.deadline, Url: strPtr(in.URL),
		Tags: tagsOrEmpty(in.Tags), IsOnline: in.IsOnline, City: v.city, CreatedBy: &a.UserID,
	})
	if err != nil {
		return EventDTO{}, err
	}
	s.notify.EventCreated(ctx, id, in.Title)
	return s.Get(ctx, id)
}

// Update replaces the fields of an event (dean).
func (s *Events) Update(ctx context.Context, a auth.Actor, id string, in EventInput) (EventDTO, error) {
	if err := requireDean(a); err != nil {
		return EventDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return EventDTO{}, httpx.ErrNotFound
	}
	v, err := checkEvent(in)
	if err != nil {
		return EventDTO{}, err
	}
	n, err := s.q.UpdateEvent(ctx, store.UpdateEventParams{
		ID: id, Type: store.EventType(in.Type), Title: in.Title, Description: in.Description, Organizer: in.Organizer,
		StartDate: pgDate(v.start), EndDate: pgDate(v.end), RegistrationDeadline: v.deadline, Url: strPtr(in.URL),
		Tags: tagsOrEmpty(in.Tags), IsOnline: in.IsOnline, City: v.city,
	})
	if err != nil {
		return EventDTO{}, err
	}
	if n == 0 {
		return EventDTO{}, httpx.ErrNotFound
	}
	return s.Get(ctx, id)
}

// Delete removes an event (dean). Achievements that pointed at it keep their data and lose the link.
func (s *Events) Delete(ctx context.Context, a auth.Actor, id string) error {
	if err := requireDean(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	n, err := s.q.DeleteEvent(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return httpx.ErrNotFound
	}
	return nil
}
