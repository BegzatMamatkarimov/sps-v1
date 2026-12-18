package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type deanHandler struct {
	svc *service.Dean
}

// deanStudentsQuery validates the filters and the page of GET /dean/students.
type deanStudentsQuery struct {
	GroupID string `json:"groupId" validate:"omitempty,uuid"`
	Risk    string `json:"risk" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	Q       string `json:"q" validate:"max=100"`
	Page    int    `json:"page" validate:"min=1"`
	Limit   int    `json:"limit" validate:"min=1,max=100"`
}

// RegisterDean mounts /dean/* (DEAN only). Event management lives in events.go.
func RegisterDean(r chi.Router, d Deps) {
	h := &deanHandler{svc: service.NewDean(d.DB, service.NewPerformanceAt(d.Queries(), d.Now))}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/analytics", h.analytics)
		r.Get("/dean/students", h.students)
		r.Get("/dean/groups", h.groups)
	}, auth.RoleDean)
}

func (h *deanHandler) analytics(w http.ResponseWriter, r *http.Request) {
	q, err := readSemesterQuery(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Analytics(r.Context(), actor(r), q.SemesterID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *deanHandler) students(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := deanStudentsQuery{GroupID: v.Get("groupId"), Risk: v.Get("risk"), Q: v.Get("q"), Page: 1, Limit: 20}
	if s := v.Get("page"); s != "" {
		q.Page = atoiOr(s, 0) // a non-number fails the min=1 rule
	}
	if s := v.Get("limit"); s != "" {
		q.Limit = atoiOr(s, 0)
	}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, total, err := h.svc.Students(r.Context(), actor(r), service.StudentsFilter{GroupID: q.GroupID, Risk: q.Risk, Q: q.Q, Page: q.Page, Limit: q.Limit})
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *deanHandler) groups(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.Groups(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func atoiOr(s string, fallback int) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' || n > 1_000_000 {
			return fallback
		}
		n = n*10 + int(c-'0')
	}
	return n
}
