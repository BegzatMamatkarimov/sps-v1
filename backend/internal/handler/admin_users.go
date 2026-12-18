package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type adminUsersHandler struct {
	svc *service.AdminUsers
}

// adminUsersQuery validates the filters and the page of GET /dean/users.
type adminUsersQuery struct {
	Role     string `json:"role" validate:"omitempty,oneof=STUDENT TEACHER ADVISOR DEAN"`
	Q        string `json:"q" validate:"max=100"`
	IsActive string `json:"isActive" validate:"omitempty,oneof=true false"`
	Page     int    `json:"page" validate:"min=1"`
	Limit    int    `json:"limit" validate:"min=1,max=100"`
}

// RegisterAdminUsers mounts /dean/users (DEAN only).
func RegisterAdminUsers(r chi.Router, d Deps) {
	h := &adminUsersHandler{svc: service.NewAdminUsers(d.DB, d.Queries(), d.Now)}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Get("/dean/users", h.list)
		r.Post("/dean/users", h.create)
		r.Patch("/dean/users/{id}", h.update)
		r.Post("/dean/users/{id}/password", h.resetPassword)
	}, auth.RoleDean)
}

func (h *adminUsersHandler) list(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := adminUsersQuery{Role: v.Get("role"), Q: v.Get("q"), IsActive: v.Get("isActive"), Page: 1, Limit: 20}
	if s := v.Get("page"); s != "" {
		q.Page = atoiOr(s, 0)
	}
	if s := v.Get("limit"); s != "" {
		q.Limit = atoiOr(s, 0)
	}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	f := service.UserFilter{Role: q.Role, Q: q.Q, Page: q.Page, Limit: q.Limit}
	if q.IsActive != "" {
		b := q.IsActive == "true"
		f.IsActive = &b
	}
	items, total, err := h.svc.List(r.Context(), actor(r), f)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *adminUsersHandler) create(w http.ResponseWriter, r *http.Request) {
	var in service.UserCreateInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	u, password, err := h.svc.Create(r.Context(), actor(r), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusCreated, map[string]any{"user": u, "password": password})
}

func (h *adminUsersHandler) update(w http.ResponseWriter, r *http.Request) {
	var in service.UserUpdateInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	u, err := h.svc.Update(r.Context(), actor(r), chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, u)
}

func (h *adminUsersHandler) resetPassword(w http.ResponseWriter, r *http.Request) {
	password, err := h.svc.ResetPassword(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"password": password})
}
