package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"sps/internal/httpx"
)

// Pinger is satisfied by *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

// RegisterHealth mounts GET /health. It pings the database: 200 db "ok" or 503 db "down".
func RegisterHealth(r chi.Router, db Pinger) {
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if db == nil || db.Ping(ctx) != nil {
			httpx.Respond(w, http.StatusServiceUnavailable, map[string]string{"status": "ok", "db": "down"})
			return
		}
		httpx.Respond(w, http.StatusOK, map[string]string{"status": "ok", "db": "ok"})
	})
}
