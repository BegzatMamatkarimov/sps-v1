package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type recommendHandler struct {
	svc *service.Recommender
}

// RegisterRecommend mounts GET /student/events/recommended (STUDENT only).
func RegisterRecommend(r chi.Router, d Deps) {
	q := d.Queries()
	h := &recommendHandler{svc: service.NewRecommender(q, service.NewPerformanceAt(q, d.Now), service.NewEvents(q, d.Now))}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/student/events/recommended", h.list)
	}, auth.RoleStudent)
}

func (h *recommendHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ForStudent(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}
