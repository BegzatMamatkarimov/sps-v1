package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/service"
)

type studentHandler struct {
	svc *service.Performance
}

// semesterQuery is the optional ?semesterId= parameter.
type semesterQuery struct {
	SemesterID string `json:"semesterId" validate:"omitempty,uuid"`
}

func readSemesterQuery(r *http.Request) (semesterQuery, error) {
	q := semesterQuery{SemesterID: r.URL.Query().Get("semesterId")}
	return q, httpx.Validate(q)
}

// RegisterStudent mounts /student/* (STUDENT only, always the caller's own data) and /semesters (any role).
func RegisterStudent(r chi.Router, d Deps) {
	h := &studentHandler{svc: service.NewPerformanceAt(d.Queries(), d.Now)}
	d.Authed(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/semesters", h.semesters)
	})
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/student/summary", h.summary)
		r.Get("/student/grades", h.grades)
		r.Get("/student/gpa-trend", h.gpaTrend)
		r.Get("/student/attendance", h.attendance)
		r.Get("/student/rating", h.rating)
	}, auth.RoleStudent)
}

func (h *studentHandler) semesters(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.Semesters(r.Context())
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func (h *studentHandler) summary(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Summary(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *studentHandler) grades(w http.ResponseWriter, r *http.Request) {
	q, err := readSemesterQuery(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Grades(r.Context(), actor(r), q.SemesterID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *studentHandler) gpaTrend(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.GPATrend(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

// ratingQuery validates ?mode= and ?scope= (defaults: gpa, group).
type ratingQuery struct {
	Mode  string `json:"mode" validate:"omitempty,oneof=gpa gpa_plus"`
	Scope string `json:"scope" validate:"omitempty,oneof=group course"`
}

func (h *studentHandler) attendance(w http.ResponseWriter, r *http.Request) {
	q, err := readSemesterQuery(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Attendance(r.Context(), actor(r), q.SemesterID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *studentHandler) rating(w http.ResponseWriter, r *http.Request) {
	q := ratingQuery{Mode: r.URL.Query().Get("mode"), Scope: r.URL.Query().Get("scope")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	if q.Mode == "" {
		q.Mode = string(domain.ModeGPA)
	}
	if q.Scope == "" {
		q.Scope = "group"
	}
	out, err := h.svc.Rating(r.Context(), actor(r), domain.RatingMode(q.Mode), q.Scope)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}
