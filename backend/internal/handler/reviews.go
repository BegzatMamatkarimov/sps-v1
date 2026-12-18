package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type reviewsHandler struct {
	svc *service.Reviews
}

// RegisterReviews mounts the advisor's inbox and the review decision (ADVISOR, own group only).
func RegisterReviews(r chi.Router, d Deps) {
	svc := service.NewReviews(d.DB)
	svc.SetNotifier(d.Notifier())
	h := &reviewsHandler{svc: svc}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/advisor/reviews", h.list)
		r.Post("/achievements/{id}/review", h.review)
	}, auth.RoleAdvisor)
}

func (h *reviewsHandler) list(w http.ResponseWriter, r *http.Request) {
	q := listQuery{Status: r.URL.Query().Get("status")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), actor(r), q.Status)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	points, err := h.svc.PointsByLevel(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": len(items), "points": points})
}

func (h *reviewsHandler) review(w http.ResponseWriter, r *http.Request) {
	var in service.ReviewInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Review(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}
