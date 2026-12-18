package handler

import (
	"errors"
	"mime"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type uploadsHandler struct {
	svc     *service.Files
	limiter *httpx.RateLimiter // per user: 20 uploads an hour
}

// RegisterUploads mounts POST /uploads (students) and GET /uploads/{id} (owner, advisor of the group, dean).
func RegisterUploads(r chi.Router, d Deps) {
	h := &uploadsHandler{svc: service.NewFiles(d.Queries(), d.UploadDir), limiter: httpx.NewRateLimiter(20, time.Hour)}
	d.ForRoles(r, func(r chi.Router) { r.Post("/uploads", h.upload) }, auth.RoleStudent)
	d.ForRoles(r, func(r chi.Router) { r.Get("/uploads/{id}", h.download) }, auth.RoleStudent, auth.RoleAdvisor, auth.RoleDean)
}

func (h *uploadsHandler) upload(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow(actor(r).UserID) {
		httpx.RespondError(w, r, httpx.ErrRateLimited)
		return
	}
	// the whole request is capped a little above the file limit (multipart framing)
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxUploadBytes+(1<<20))
	file, header, err := r.FormFile("file")
	if err != nil {
		code := "required"
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			code = "too_long"
		} else if !errors.Is(err, http.ErrMissingFile) {
			code = "invalid"
		}
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"file": code}})
		return
	}
	defer func() { _ = file.Close() }()
	data, err := service.ReadLimited(file)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	out, err := h.svc.Upload(r.Context(), actor(r), header.Filename, data)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusCreated, out)
}

func (h *uploadsHandler) download(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.Open(r.Context(), actor(r), chi.URLParam(r, "id"))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	defer func() { _ = f.Data.Close() }()
	w.Header().Set("Content-Type", f.Mime)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": f.Name}))
	w.Header().Set("Cache-Control", "private, no-store")
	// the file is shown by the browser's own viewer, never inside another page
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	http.ServeContent(w, r, "", time.Time{}, f.Data)
}
