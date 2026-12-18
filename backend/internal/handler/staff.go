package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/service"
)

type staffHandler struct {
	svc *service.Staff
}

// advisorStudentsQuery validates ?risk= and ?q=.
type advisorStudentsQuery struct {
	Risk string `json:"risk" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	Q    string `json:"q" validate:"max=100"`
}

func newStaffService(d Deps) *service.Staff {
	return service.NewStaff(d.DB, service.NewPerformanceAt(d.Queries(), d.Now), service.NewAchievements(d.DB))
}

// RegisterStaff mounts the advisor area (own group only) and the student page for advisors and the dean.
func RegisterStaff(r chi.Router, d Deps) {
	h := &staffHandler{svc: newStaffService(d)}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/advisor/overview", h.overview)
		r.Get("/advisor/students", h.students)
		r.Get("/advisor/rating", h.rating)
	}, auth.RoleAdvisor)
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/students/{id}", h.profile)
	}, auth.RoleAdvisor, auth.RoleDean)
}

func (h *staffHandler) overview(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Overview(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *staffHandler) students(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := advisorStudentsQuery{Risk: v.Get("risk"), Q: v.Get("q")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.Students(r.Context(), actor(r), q.Risk, q.Q)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *staffHandler) profile(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Profile(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *staffHandler) rating(w http.ResponseWriter, r *http.Request) {
	mode, err := readRatingMode(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Rating(r.Context(), actor(r), mode)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

// readRatingMode validates ?mode= (default gpa).
func readRatingMode(r *http.Request) (domain.RatingMode, error) {
	q := struct {
		Mode string `json:"mode" validate:"omitempty,oneof=gpa gpa_plus"`
	}{Mode: r.URL.Query().Get("mode")}
	if err := httpx.Validate(q); err != nil {
		return "", err
	}
	if q.Mode == "" {
		return domain.ModeGPA, nil
	}
	return domain.RatingMode(q.Mode), nil
}
