package handler

import (
	"mime"
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type reportsHandler struct {
	svc *service.Reports
}

// RegisterReports mounts the downloads: transcript and portfolio (student, advisor, dean) and the group
// report (advisor, dean). A teacher gets 403 on all of them.
func RegisterReports(r chi.Router, d Deps) {
	perf := service.NewPerformanceAt(d.Queries(), d.Now)
	ach := service.NewAchievements(d.DB)
	if d.Now != nil {
		ach.SetClock(d.Now)
	}
	staff := service.NewStaff(d.DB, perf, ach)
	h := &reportsHandler{svc: service.NewReports(d.Queries(), perf, staff, ach, d.Now)}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/reports/transcript", h.transcript)
		r.Get("/reports/portfolio", h.portfolio)
	}, auth.RoleStudent, auth.RoleAdvisor, auth.RoleDean)
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/reports/group/{id}", h.group)
	}, auth.RoleAdvisor, auth.RoleDean)
}

// format reads ?format=pdf|xlsx (pdf by default).
func format(r *http.Request) (string, error) {
	f := r.URL.Query().Get("format")
	switch f {
	case "":
		return service.FormatPDF, nil
	case service.FormatPDF, service.FormatXLSX:
		return f, nil
	}
	return "", httpx.ErrValidation{Fields: map[string]string{"format": "invalid"}}
}

func send(w http.ResponseWriter, f service.ReportFile) {
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Filename}))
	_, _ = w.Write(f.Data)
}

func (h *reportsHandler) transcript(w http.ResponseWriter, r *http.Request) {
	format, err := format(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	f, err := h.svc.Transcript(r.Context(), actor(r), r.URL.Query().Get("studentId"), format)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	send(w, f)
}

func (h *reportsHandler) portfolio(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.Portfolio(r.Context(), actor(r), r.URL.Query().Get("studentId"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	send(w, f)
}

func (h *reportsHandler) group(w http.ResponseWriter, r *http.Request) {
	format, err := format(r)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	f, err := h.svc.Group(r.Context(), actor(r), chi.URLParam(r, "id"), r.URL.Query().Get("semesterId"), format)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	send(w, f)
}
