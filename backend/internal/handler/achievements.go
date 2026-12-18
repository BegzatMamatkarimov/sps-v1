package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type achievementsHandler struct {
	svc *service.Achievements
}

// listQuery validates ?status= and ?type=.
type listQuery struct {
	Status string `json:"status" validate:"omitempty,oneof=PENDING APPROVED REJECTED"`
	Type   string `json:"type" validate:"omitempty,oneof=HACKATHON OLYMPIAD CERTIFICATE PUBLICATION SPORT"`
}

// RegisterAchievements mounts /achievements (students write and list their own; advisors and the dean
// read) and, from S4-06, the review endpoints.
func RegisterAchievements(r chi.Router, d Deps) {
	svc := service.NewAchievements(d.DB)
	if d.Now != nil {
		svc.SetClock(d.Now)
	}
	h := &achievementsHandler{svc: svc}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/achievements", h.list)
		r.Post("/achievements", h.create)
		r.Patch("/achievements/{id}", h.update)
		r.Delete("/achievements/{id}", h.delete)
	}, auth.RoleStudent)
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/achievements/{id}", h.get)
	}, auth.RoleStudent, auth.RoleAdvisor, auth.RoleDean)
}

func (h *achievementsHandler) list(w http.ResponseWriter, r *http.Request) {
	q := listQuery{Status: r.URL.Query().Get("status"), Type: r.URL.Query().Get("type")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), actor(r), q.Status, q.Type)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *achievementsHandler) create(w http.ResponseWriter, r *http.Request) {
	var in service.AchievementInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Create(r.Context(), actor(r), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusCreated, out)
}

func (h *achievementsHandler) get(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Get(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *achievementsHandler) update(w http.ResponseWriter, r *http.Request) {
	var in service.AchievementInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Update(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, out)
}

func (h *achievementsHandler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), actor(r), chi.URLParam(r, "id")); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusNoContent, nil)
}
