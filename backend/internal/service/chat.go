package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// HistoryLimit is how many of the latest messages Accept returns: the assistant uses the last
// ai.HistoryWindow, a little more is kept for the user message pair that follows.
const HistoryLimit = 20

// TitleLength is the number of characters of the first message used as the session title.
const TitleLength = 60

// Chat stores the sessions and messages of the AI assistant. Every method is scoped to the actor:
// a session of someone else is "not found". The reply itself is produced by internal/ai.
type Chat struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewChat(pool *pgxpool.Pool) *Chat { return &Chat{pool: pool, q: store.New(pool)} }

// requireChatUser: the assistant serves students and teachers (docs/api.md#access).
func requireChatUser(a auth.Actor) error {
	if a.Role != auth.RoleStudent && a.Role != auth.RoleTeacher {
		return httpx.ErrForbidden
	}
	return nil
}

type SessionDTO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
}

type MessageDTO struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	Model     string `json:"model,omitempty"`
}

type SessionDetailDTO struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Messages []MessageDTO `json:"messages"`
}

// Sessions lists the actor's sessions, newest activity first.
func (s *Chat) Sessions(ctx context.Context, a auth.Actor) ([]SessionDTO, error) {
	if err := requireChatUser(a); err != nil {
		return nil, err
	}
	rows, err := s.q.ListChatSessions(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]SessionDTO, len(rows))
	for i, r := range rows {
		out[i] = SessionDTO{ID: r.ID, Title: r.Title, UpdatedAt: r.UpdatedAt.Time.UTC().Format(time.RFC3339)}
	}
	return out, nil
}

// Create starts an empty session; its title is set by the first message.
func (s *Chat) Create(ctx context.Context, a auth.Actor) (SessionDTO, error) {
	if err := requireChatUser(a); err != nil {
		return SessionDTO{}, err
	}
	r, err := s.q.InsertChatSession(ctx, a.UserID)
	if err != nil {
		return SessionDTO{}, err
	}
	return SessionDTO{ID: r.ID, Title: r.Title}, nil
}

func (s *Chat) own(ctx context.Context, a auth.Actor, id string) (store.GetChatSessionRow, error) {
	if err := requireChatUser(a); err != nil {
		return store.GetChatSessionRow{}, err
	}
	if !httpx.IsUUID(id) {
		return store.GetChatSessionRow{}, httpx.ErrNotFound
	}
	r, err := s.q.GetChatSession(ctx, store.GetChatSessionParams{ID: id, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, httpx.ErrNotFound
	}
	return r, err
}

// Owns reports ErrNotFound unless the session belongs to the actor.
func (s *Chat) Owns(ctx context.Context, a auth.Actor, id string) error {
	_, err := s.own(ctx, a, id)
	return err
}

// Get returns a session with its messages (user and assistant only).
func (s *Chat) Get(ctx context.Context, a auth.Actor, id string) (SessionDetailDTO, error) {
	sess, err := s.own(ctx, a, id)
	if err != nil {
		return SessionDetailDTO{}, err
	}
	rows, err := s.q.ListChatMessages(ctx, sess.ID)
	if err != nil {
		return SessionDetailDTO{}, err
	}
	out := SessionDetailDTO{ID: sess.ID, Title: sess.Title, Messages: make([]MessageDTO, len(rows))}
	for i, m := range rows {
		out.Messages[i] = MessageDTO{ID: m.ID, Role: m.Role, Content: m.Content, CreatedAt: m.CreatedAt.Time.UTC().Format(time.RFC3339)}
		if m.Model != nil {
			out.Messages[i].Model = *m.Model
		}
	}
	return out, nil
}

// Delete removes a session with its messages.
func (s *Chat) Delete(ctx context.Context, a auth.Actor, id string) error {
	if err := requireChatUser(a); err != nil {
		return err
	}
	if !httpx.IsUUID(id) {
		return httpx.ErrNotFound
	}
	n, err := s.q.DeleteChatSession(ctx, store.DeleteChatSessionParams{ID: id, UserID: a.UserID})
	if err != nil {
		return err
	}
	if n == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

// HistoryMessage is a stored message handed to the assistant as context.
type HistoryMessage struct {
	Role    string // "user" or "assistant"
	Content string
}

// Locale is the interface language the actor chose (ru, kk or en).
func (s *Chat) Locale(ctx context.Context, a auth.Actor) (string, error) {
	u, err := s.q.GetUserByID(ctx, a.UserID)
	if err != nil {
		return "", err
	}
	return u.Locale, nil
}

// Accept checks the session belongs to the actor, loads its earlier messages, stores the new user
// message (the first one also names the session) and returns the earlier messages. The user message
// is saved before the provider is called, so it survives a provider failure.
func (s *Chat) Accept(ctx context.Context, a auth.Actor, sessionID, content string) ([]HistoryMessage, error) {
	sess, err := s.own(ctx, a, sessionID)
	if err != nil {
		return nil, err
	}
	var history []HistoryMessage
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		rows, err := q.ListRecentChatMessages(ctx, store.ListRecentChatMessagesParams{SessionID: sess.ID, RowLimit: HistoryLimit})
		if err != nil {
			return err
		}
		history = make([]HistoryMessage, len(rows))
		for i, m := range rows {
			history[i] = HistoryMessage{Role: m.Role, Content: m.Content}
		}
		if _, err := q.InsertChatMessage(ctx, store.InsertChatMessageParams{SessionID: sess.ID, Role: "user", Content: content}); err != nil {
			return err
		}
		if sess.Title == "" {
			return q.SetChatTitleIfEmpty(ctx, store.SetChatTitleIfEmptyParams{ID: sess.ID, Title: Title(content)})
		}
		return nil
	})
	return history, err
}

// SaveAnswer stores the assistant's final answer with the provider and model that wrote it.
func (s *Chat) SaveAnswer(ctx context.Context, a auth.Actor, sessionID, content, provider, model string) (string, error) {
	if err := s.Owns(ctx, a, sessionID); err != nil {
		return "", err
	}
	r, err := s.q.InsertChatMessage(ctx, store.InsertChatMessageParams{SessionID: sessionID, Role: "assistant", Content: content, Provider: &provider, Model: &model})
	return r.ID, err
}

// Title is the first TitleLength characters of a message, on one line.
func Title(content string) string {
	one := strings.Join(strings.Fields(content), " ")
	r := []rune(one)
	if len(r) > TitleLength {
		r = r[:TitleLength]
	}
	return string(r)
}
