package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
)

type authHandler struct {
	svc       *service.Auth
	secure    bool
	pwLimiter *httpx.RateLimiter // per user: a stolen session must not brute-force the current password
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,max=254"`
	Password string `json:"password" validate:"required,maxbytes=72"`
}

type localeRequest struct {
	Locale string `json:"locale" validate:"required,oneof=ru kk en"`
}

type passwordRequest struct {
	CurrentPassword string `json:"currentPassword" validate:"required,maxbytes=72"`
	NewPassword     string `json:"newPassword" validate:"required,min=8,maxbytes=72"`
}

// RegisterAuth mounts /auth/login, /auth/logout and /me endpoints.
func RegisterAuth(r chi.Router, d Deps) {
	h := &authHandler{
		svc: service.NewAuth(d.Queries(), d.JWTSecret), secure: d.Production,
		pwLimiter: httpx.NewRateLimiter(5, time.Minute),
	}
	limiter := httpx.NewRateLimiter(10, time.Minute).WithTrustedProxies(d.Proxies)

	r.With(httpx.NoStore, limiter.Limit).Post("/auth/login", h.login)
	d.Authed(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		r.Post("/auth/logout", h.logout)
		r.Get("/me", h.me)
		r.Patch("/me", h.patchMe)
		r.Post("/me/password", h.changePassword)
	})
}

func (h *authHandler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: auth.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: h.secure,
	}
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	user, token, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	http.SetCookie(w, h.cookie(token, int(service.TokenTTL.Seconds())))
	httpx.Respond(w, http.StatusOK, map[string]any{"user": user})
}

func (h *authHandler) logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, h.cookie("", -1))
	httpx.Respond(w, http.StatusNoContent, nil)
}

func actor(r *http.Request) auth.Actor {
	a, _ := auth.ActorFrom(r.Context())
	return a
}

func (h *authHandler) me(w http.ResponseWriter, r *http.Request) {
	user, err := h.svc.Me(r.Context(), actor(r))
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"user": user})
}

func (h *authHandler) patchMe(w http.ResponseWriter, r *http.Request) {
	var req localeRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	user, err := h.svc.UpdateLocale(r.Context(), actor(r), req.Locale)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]any{"user": user})
}

func (h *authHandler) changePassword(w http.ResponseWriter, r *http.Request) {
	var req passwordRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	if !h.pwLimiter.Allow(actor(r).UserID) {
		httpx.RespondError(w, r, httpx.ErrRateLimited)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), actor(r), req.CurrentPassword, req.NewPassword); err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusNoContent, nil)
}
