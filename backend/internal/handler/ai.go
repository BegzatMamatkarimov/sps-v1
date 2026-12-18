package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"sps/internal/ai"
	"sps/internal/auth"
	"sps/internal/config"
	"sps/internal/httpx"
	"sps/internal/service"
)

const (
	messagesPerHour = 20
	sessionsPerHour = 20
)

// maxReplyTime bounds one whole reply, provider fallback included (a var: tests shorten it).
var maxReplyTime = 2 * time.Minute

type aiHandler struct {
	svc       *service.Chat
	assistant *ai.Assistant
	messages  *httpx.RateLimiter // per user: 20 messages an hour
	sessions  *httpx.RateLimiter // per user: 20 new sessions an hour
	busy      sync.Map           // user id -> struct{}: one reply at a time per user
}

type messageInput struct {
	Content string `json:"content" validate:"required,max=2000"`
	// Provider is the user's choice from the model picker: tried first, the rest of the chain follows.
	Provider string `json:"provider" validate:"omitempty,max=40"`
}

// RegisterAI mounts /ai/* for STUDENT and TEACHER: own sessions only, replies streamed as SSE.
func RegisterAI(r chi.Router, d Deps) {
	assistant := d.Assistant
	if assistant == nil { // no providers wired (router tests): the mock answers
		assistant = ai.NewAssistant(ai.BuildChain(config.AIConfig{}), ai.DefaultRegistry(d.AIServices()), d.Now)
	}
	h := &aiHandler{
		svc: service.NewChat(d.DB), assistant: assistant,
		messages: httpx.NewRateLimiter(messagesPerHour, time.Hour), sessions: httpx.NewRateLimiter(sessionsPerHour, time.Hour),
	}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/ai/sessions", h.list)
		r.Post("/ai/sessions", h.create)
		r.Get("/ai/sessions/{id}", h.get)
		r.Delete("/ai/sessions/{id}", h.delete)
		r.Post("/ai/sessions/{id}/messages", h.message)
		r.Get("/ai/models", h.models)
	}, auth.RoleStudent, auth.RoleTeacher)
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/ai/status", h.status)
	}, auth.RoleDean)
}

// models lists the providers the picker can offer. The order is the fallback order of "Auto".
func (h *aiHandler) models(w http.ResponseWriter, r *http.Request) {
	httpx.Respond(w, http.StatusOK, map[string]any{"items": h.assistant.Chain().Models()})
}

// status shows the in-memory counters of every provider. It never calls a provider: a ping would spend quota.
func (h *aiHandler) status(w http.ResponseWriter, r *http.Request) {
	httpx.Respond(w, http.StatusOK, map[string]any{"items": h.assistant.Chain().Status()})
}

func (h *aiHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.Sessions(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func (h *aiHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := httpx.Decode(w, r, &body); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	if !h.sessions.Allow(actor(r).UserID) {
		httpx.RespondError(w, r, httpx.ErrRateLimited)
		return
	}
	out, err := h.svc.Create(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusCreated, out)
}

func (h *aiHandler) get(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Get(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *aiHandler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), actor(r), chi.URLParam(r, "id")); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sse writes server-sent events and flushes after each one.
type sse struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

// writeTimeout bounds one write: a client that stops reading must not hold the handler for ever.
const writeTimeout = 15 * time.Second

func (s *sse) send(event string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_ = s.rc.SetWriteDeadline(time.Now().Add(writeTimeout))
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, b); err != nil {
		return err
	}
	return s.rc.Flush()
}

func (h *aiHandler) message(w http.ResponseWriter, r *http.Request) {
	a := actor(r)
	var in messageInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	in.Content = strings.TrimSpace(in.Content)
	if in.Content == "" {
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"content": "required"}})
		return
	}
	if in.Provider != "" && !slices.ContainsFunc(h.assistant.Chain().Models(), func(m ai.ModelInfo) bool { return m.Provider == in.Provider }) {
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"provider": "invalid"}})
		return
	}
	sessionID := chi.URLParam(r, "id")
	// the session is checked first so that a foreign id never reveals anything and never costs a slot
	if err := h.svc.Owns(r.Context(), a, sessionID); err != nil {
		httpx.RespondError(w, r, err)
		return
	}

	stream := &sse{w: w, rc: http.NewResponseController(w)}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")                    // proxies must not buffer the stream
	_ = stream.rc.SetWriteDeadline(time.Now().Add(writeTimeout)) // the server-wide write timeout is for ordinary responses
	w.WriteHeader(http.StatusOK)
	_ = stream.rc.Flush()

	// one reply at a time per user: the hourly limit alone would allow 20 parallel two-minute streams
	if _, loaded := h.busy.LoadOrStore(a.UserID, struct{}{}); loaded {
		_ = stream.send("error", map[string]string{"code": "rate_limited"})
		return
	}
	defer h.busy.Delete(a.UserID)
	// the slot is taken before the provider is called on purpose: a failed call still costs the user a message
	if !h.messages.Allow(a.UserID) {
		_ = stream.send("error", map[string]string{"code": "rate_limited"})
		return
	}
	history, err := h.svc.Accept(r.Context(), a, sessionID, in.Content)
	if err != nil { // the session was checked above, so this is a storage failure
		slog.ErrorContext(r.Context(), "ai: cannot store the message", "err", err)
		_ = stream.send("error", map[string]string{"code": "ai_unavailable"})
		return
	}
	locale, err := h.svc.Locale(r.Context(), a)
	if err != nil {
		_ = stream.send("error", map[string]string{"code": "ai_unavailable"})
		return
	}
	hist := make([]ai.HistoryMessage, len(history))
	for i, m := range history {
		hist[i] = ai.HistoryMessage{Role: ai.Role(m.Role), Content: m.Content}
	}

	ctx, cancel := context.WithTimeout(r.Context(), maxReplyTime)
	defer cancel()
	var answer strings.Builder
	finished := false
	for ev := range h.assistant.ReplyWith(ctx, a, locale, hist, in.Content, in.Provider) {
		var err error
		switch ev.Kind {
		case ai.EventDelta:
			answer.WriteString(ev.Text)
			err = stream.send("delta", map[string]string{"text": ev.Text})
		case ai.EventTool:
			answer.Reset() // text written before a tool call is not part of the final answer; the client drops it too
			err = stream.send("tool", map[string]string{"name": ev.Tool})
		case ai.EventDone:
			finished = true
			id, saveErr := h.svc.SaveAnswer(context.WithoutCancel(ctx), a, sessionID, answer.String(), ev.Provider, ev.Model)
			if saveErr != nil {
				_ = stream.send("error", map[string]string{"code": "ai_unavailable"})
				return
			}
			err = stream.send("done", map[string]string{"messageId": id, "provider": ev.Provider, "model": ev.Model})
		case ai.EventError:
			finished = true
			err = stream.send("error", map[string]string{"code": "ai_unavailable"})
		}
		if err != nil { // the client went away: stop the provider call
			cancel()
			return
		}
	}
	if !finished && r.Context().Err() == nil { // the reply timed out: never end a stream silently
		_ = stream.send("error", map[string]string{"code": "ai_unavailable"})
	}
}

// AIServices are the use-cases the assistant's tools call.
func (d Deps) AIServices() ai.Services {
	perf := service.NewPerformanceAt(d.Queries(), d.Now)
	events := service.NewEvents(d.Queries(), d.Now)
	return ai.Services{
		Performance:  perf,
		Achievements: service.NewAchievements(d.DB),
		Events:       events,
		Teacher:      service.NewTeacher(d.DB, perf),
		Recommender:  service.NewRecommender(d.Queries(), perf, events),
	}
}
