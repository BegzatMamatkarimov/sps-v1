package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type scheduleHandler struct {
	svc *service.Schedule
}

// RegisterSchedule mounts the dean's slot editor (DEAN) and the personal week (STUDENT, TEACHER).
func RegisterSchedule(r chi.Router, d Deps) {
	h := &scheduleHandler{svc: service.NewSchedule(d.DB, d.Queries(), d.Now)}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/schedule", h.list)
		r.Post("/dean/schedule", write(h.svc.Create, http.StatusCreated))
		r.Patch("/dean/schedule/{id}", writeID(h.svc.Update))
		r.Delete("/dean/schedule/{id}", remove(h.svc.Delete))
	}, auth.RoleDean)
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/schedule/me", h.me)
	}, auth.RoleStudent, auth.RoleTeacher)
}

// scheduleQuery validates ?groupId=, ?teacherId= and ?semesterId=.
type scheduleQuery struct {
	GroupID    string `json:"groupId" validate:"omitempty,uuid"`
	TeacherID  string `json:"teacherId" validate:"omitempty,uuid"`
	SemesterID string `json:"semesterId" validate:"omitempty,uuid"`
}

func (h *scheduleHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	in := scheduleQuery{GroupID: q.Get("groupId"), TeacherID: q.Get("teacherId"), SemesterID: q.Get("semesterId")}
	if err := httpx.Validate(in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), actor(r), in.GroupID, in.TeacherID, in.SemesterID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func (h *scheduleHandler) me(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Me(r.Context(), actor(r), r.URL.Query().Get("weekStart"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}
