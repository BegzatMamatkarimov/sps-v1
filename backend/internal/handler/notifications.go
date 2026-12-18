package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type notificationsHandler struct {
	svc *service.Notifications
}

// RegisterNotifications mounts the bell and the page of notices for every role (own rows only).
func RegisterNotifications(r chi.Router, d Deps) {
	h := &notificationsHandler{svc: service.NewNotifications(d.Queries())}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/notifications", h.list)
		r.Get("/notifications/unread-count", h.unreadCount)
		r.Post("/notifications/read-all", h.readAll)
		r.Post("/notifications/{id}/read", h.read)
	}, auth.RoleStudent, auth.RoleTeacher, auth.RoleAdvisor, auth.RoleDean)
}

type notificationsQuery struct {
	Unread string `json:"unread" validate:"omitempty,oneof=true false"`
	Page   int    `json:"page" validate:"min=1"`
	Limit  int    `json:"limit" validate:"min=1,max=100"`
}

func (h *notificationsHandler) list(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := notificationsQuery{Unread: v.Get("unread"), Page: 1, Limit: 20}
	if s := v.Get("page"); s != "" {
		q.Page = atoiOr(s, 0)
	}
	if s := v.Get("limit"); s != "" {
		q.Limit = atoiOr(s, 0)
	}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, total, err := h.svc.List(r.Context(), actor(r), q.Unread == "true", q.Page, q.Limit)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *notificationsHandler) unreadCount(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.UnreadCount(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]int{"count": n})
}

func (h *notificationsHandler) read(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.MarkRead(r.Context(), actor(r), chi.URLParam(r, "id")); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusNoContent, nil)
}

func (h *notificationsHandler) readAll(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.MarkAllRead(r.Context(), actor(r)); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusNoContent, nil)
}
