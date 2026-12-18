package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type teacherHandler struct {
	svc *service.Teacher
}

// RegisterTeacher mounts /teacher/* (TEACHER only; every query is scoped to the caller's own offerings).
func RegisterTeacher(r chi.Router, d Deps) {
	perf := service.NewPerformanceAt(d.Queries(), d.Now)
	svc := service.NewTeacher(d.DB, perf)
	svc.SetNotifier(d.Notifier())
	if d.Now != nil {
		svc.SetClock(d.Now)
	}
	h := &teacherHandler{svc: svc}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/teacher/offerings", h.offerings)
		r.Get("/teacher/offerings/{id}", h.offering)
		r.Put("/teacher/offerings/{id}/grades", h.saveGrades)
		r.Get("/teacher/offerings/{id}/attendance", h.attendance)
		r.Put("/teacher/offerings/{id}/attendance", h.saveAttendance)
		r.Get("/teacher/at-risk", h.atRisk)
	}, auth.RoleTeacher)
}

func (h *teacherHandler) offerings(w http.ResponseWriter, r *http.Request) {
	q, err := readSemesterQuery(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), actor(r), q.SemesterID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func (h *teacherHandler) offering(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Detail(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *teacherHandler) saveGrades(w http.ResponseWriter, r *http.Request) {
	var in service.GradesInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.SaveGrades(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *teacherHandler) attendance(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Attendance(r.Context(), actor(r), chi.URLParam(r, "id"), r.URL.Query().Get("date"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *teacherHandler) saveAttendance(w http.ResponseWriter, r *http.Request) {
	var in service.AttendanceInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.SaveAttendance(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *teacherHandler) atRisk(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.AtRisk(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}
