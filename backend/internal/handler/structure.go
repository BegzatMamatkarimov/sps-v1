package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type structureHandler struct {
	svc *service.Structure
}

// RegisterStructure mounts the dean's CRUD of groups, subjects and semesters (DEAN only).
func RegisterStructure(r chi.Router, d Deps) {
	h := &structureHandler{svc: service.NewStructure(d.DB, d.Queries())}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Post("/dean/groups", write(h.svc.CreateGroup, http.StatusCreated))
		r.Patch("/dean/groups/{id}", writeID(h.svc.UpdateGroup))
		r.Delete("/dean/groups/{id}", remove(h.svc.DeleteGroup))
		r.Get("/dean/subjects", h.listSubjects)
		r.Post("/dean/subjects", write(h.svc.CreateSubject, http.StatusCreated))
		r.Patch("/dean/subjects/{id}", writeID(h.svc.UpdateSubject))
		r.Delete("/dean/subjects/{id}", remove(h.svc.DeleteSubject))
		r.Get("/dean/offerings", h.listOfferings)
		r.Post("/dean/offerings", write(h.svc.CreateOffering, http.StatusCreated))
		r.Patch("/dean/offerings/{id}", writeID(h.svc.UpdateOffering))
		r.Delete("/dean/offerings/{id}", remove(h.svc.DeleteOffering))
		r.Post("/dean/semesters", write(h.svc.CreateSemester, http.StatusCreated))
		r.Patch("/dean/semesters/{id}", writeID(h.svc.UpdateSemester))
		r.Delete("/dean/semesters/{id}", remove(h.svc.DeleteSemester))
	}, auth.RoleDean)
}

// write adapts a create method: decode the body, call, answer with the status.
func write[In, Out any](fn func(ctx context.Context, a auth.Actor, in In) (Out, error), status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := httpx.Decode(w, r, &in); err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		out, err := fn(r.Context(), actor(r), in)
		if err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		httpx.Respond(w, status, out)
	}
}

// writeID adapts an update method that also takes the {id} of the path.
func writeID[In, Out any](fn func(ctx context.Context, a auth.Actor, id string, in In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := httpx.Decode(w, r, &in); err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		out, err := fn(r.Context(), actor(r), chi.URLParam(r, "id"), in)
		if err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		httpx.Respond(w, http.StatusOK, out)
	}
}

// remove adapts a delete method: 204 on success.
func remove(fn func(ctx context.Context, a auth.Actor, id string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(r.Context(), actor(r), chi.URLParam(r, "id")); err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		httpx.Respond(w, http.StatusNoContent, nil)
	}
}

func (h *structureHandler) listSubjects(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListSubjects(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}

// offeringsQuery validates ?semesterId= and ?groupId=.
type offeringsQuery struct {
	SemesterID string `json:"semesterId" validate:"omitempty,uuid"`
	GroupID    string `json:"groupId" validate:"omitempty,uuid"`
}

func (h *structureHandler) listOfferings(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := offeringsQuery{SemesterID: v.Get("semesterId"), GroupID: v.Get("groupId")}
	if err := httpx.Validate(q); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	items, err := h.svc.ListOfferings(r.Context(), actor(r), q.SemesterID, q.GroupID)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"items": items})
}
