package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type riskInsightHandler struct {
	svc *service.RiskInsight
}

// RegisterRiskInsight mounts /dean/risk-model and /dean/risk-compare (DEAN only).
func RegisterRiskInsight(r chi.Router, d Deps) {
	q := d.Queries()
	h := &riskInsightHandler{svc: service.NewRiskInsight(q, service.NewPerformanceAt(q, d.Now))}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/risk-model", h.model)
		r.Get("/dean/risk-compare", h.compare)
	}, auth.RoleDean)
}

func (h *riskInsightHandler) model(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Model(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *riskInsightHandler) compare(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Compare(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}
