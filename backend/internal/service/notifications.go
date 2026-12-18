package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Notice kinds (the notification_kind enum). The text is built by the client from the kind and the payload.
const (
	NoticeAchievementReviewed = "ACHIEVEMENT_REVIEWED" // payload {achievementId, title, status}
	NoticeRiskChanged         = "RISK_CHANGED"         // payload {studentId, studentName, from, to, method}
	NoticeEventCreated        = "EVENT_CREATED"        // payload {eventId, title}
)

// Notifications serves the bell and the page of notices; every call is about the caller's own rows.
type Notifications struct {
	q *store.Queries
}

func NewNotifications(q *store.Queries) *Notifications { return &Notifications{q: q} }

// NoticeDTO is one row of GET /notifications.
type NoticeDTO struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
	ReadAt    *time.Time      `json:"readAt"`
	CreatedAt time.Time       `json:"createdAt"`
}

// List is GET /notifications?unread&page&limit, newest first.
func (s *Notifications) List(ctx context.Context, a auth.Actor, unreadOnly bool, page, limit int) ([]NoticeDTO, int, error) {
	total, err := s.q.NotifCount(ctx, store.NotifCountParams{UserID: a.UserID, UnreadOnly: unreadOnly})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.NotifList(ctx, store.NotifListParams{UserID: a.UserID, UnreadOnly: unreadOnly, PageLimit: int32(limit), PageOffset: int32((page - 1) * limit)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]NoticeDTO, len(rows))
	for i, r := range rows {
		out[i] = NoticeDTO{ID: r.ID, Kind: r.Kind, Payload: json.RawMessage(r.Payload), ReadAt: tsPtr(r.ReadAt), CreatedAt: r.CreatedAt.Time}
	}
	return out, int(total), nil
}

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// UnreadCount is GET /notifications/unread-count.
func (s *Notifications) UnreadCount(ctx context.Context, a auth.Actor) (int, error) {
	n, err := s.q.NotifUnreadCount(ctx, a.UserID)
	return int(n), err
}

// MarkRead is POST /notifications/{id}/read: a foreign or unknown id is 404, a notice already read stays read.
func (s *Notifications) MarkRead(ctx context.Context, a auth.Actor, id string) error {
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	n, err := s.q.NotifMarkRead(ctx, store.NotifMarkReadParams{ID: id, UserID: a.UserID})
	if err != nil {
		return err
	}
	if n == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

// MarkAllRead is POST /notifications/read-all.
func (s *Notifications) MarkAllRead(ctx context.Context, a auth.Actor) error {
	return s.q.NotifMarkAllRead(ctx, a.UserID)
}
