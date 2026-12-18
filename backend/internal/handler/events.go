package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type eventsHandler struct {
	svc *service.Events
}

// eventsQuery validates ?type=, ?when= and ?q=.
type eventsQuery struct {
	Type string `json:"type" validate:"omitempty,oneof=HACKATHON OLYMPIAD CONFERENCE OTHER"`
	When string `json:"when" validate:"omitempty,oneof=upcoming past all"`
	Q    string `json:"q" validate:"max=100"`
}

// RegisterEvents mounts the events catalog: every role reads, only the dean writes.
func RegisterEvents(r chi.Router, d Deps) {
	svc := service.NewEvents(d.Queries(), d.Now)
	svc.SetNotifier(d.Notifier())
	h := &eventsHandler{svc: svc}
	d.Authed(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/events", h.list)
		r.Get("/events/{id}", h.get)
	})
	d.ForRoles(r, func(r chi.Router) {
		r.Post("/events", h.create)
		r.Patch("/events/{id}", h.update)
		r.Delete("/events/{id}", h.delete)
	}, auth.RoleDean)
}

func (h *eventsHandler) list(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := eventsQuery{Type: v.Get("type"), When: v.Get("when"), Q: v.Get("q")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), q.Type, q.When, q.Q)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *eventsHandler) get(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *eventsHandler) create(w http.ResponseWriter, r *http.Request) {
	var in service.EventInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Create(r.Context(), actor(r), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusCreated, out)
}

func (h *eventsHandler) update(w http.ResponseWriter, r *http.Request) {
	var in service.EventInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Update(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *eventsHandler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), actor(r), chi.URLParam(r, "id")); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusNoContent, nil)
}
