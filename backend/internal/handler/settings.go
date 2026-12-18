package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type settingsHandler struct {
	svc *service.Settings
}

// RegisterSettings mounts the dean's configuration editor (DEAN only). Formulas read the settings on every
// request, so a saved value is in effect immediately.
func RegisterSettings(r chi.Router, d Deps) {
	svc := service.NewSettings(d.DB, d.Queries())
	svc.SetNotifier(d.Notifier())
	h := &settingsHandler{svc: svc}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/settings", h.get)
		r.Put("/dean/settings/{key}", h.putSetting)
		r.Put("/dean/grade-scale", h.putScale)
		r.Put("/dean/achievement-points", h.putPoints)
	}, auth.RoleDean)
}

func (h *settingsHandler) get(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Get(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *settingsHandler) putSetting(w http.ResponseWriter, r *http.Request) {
	var in service.SettingValueInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	v, err := h.svc.PutSetting(r.Context(), actor(r), chi.URLParam(r, "key"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"key": chi.URLParam(r, "key"), "value": v})
}

func (h *settingsHandler) putScale(w http.ResponseWriter, r *http.Request) {
	var in service.ScaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.PutGradeScale(r.Context(), actor(r), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

func (h *settingsHandler) putPoints(w http.ResponseWriter, r *http.Request) {
	var in service.PointsInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.PutAchievementPoints(r.Context(), actor(r), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}
