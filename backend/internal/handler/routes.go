package handler

import (
	"context"
	"errors"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/ai"
	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
	"sps/internal/store"
)

// Deps are the shared dependencies of all handlers.
type Deps struct {
	DB         *pgxpool.Pool
	JWTSecret  []byte
	UploadDir  string
	Now        func() time.Time     // the clock of date rules (tests inject it); nil means time.Now
	Production bool                 // secure cookies
	Assistant  *ai.Assistant        // the AI assistant; nil means the mock provider
	Proxies    httpx.TrustedProxies // proxies whose X-Forwarded-For is believed (TRUSTED_PROXIES)
}

// Queries returns the sqlc queries bound to the pool (nil-safe for router tests without a DB).
func (d Deps) Queries() *store.Queries {
	if d.DB == nil {
		return store.New(nil)
	}
	return store.New(d.DB)
}

// Notifier writes the notices of the actions that cause them (a review, an event, a grade, a setting).
func (d Deps) Notifier() *service.Notifier {
	return service.NewNotifier(d.Queries(), service.NewPerformanceAt(d.Queries(), d.Now))
}

// roleLookup loads the current role of a user from the database.
func (d Deps) roleLookup(ctx context.Context, userID string) (auth.Role, error) {
	role, err := d.Queries().GetUserRole(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", auth.ErrUnknownUser
	}
	if err != nil {
		return "", err
	}
	return auth.Role(role), nil
}

// Authed mounts routes available to any authenticated role (401 for anonymous callers).
func (d Deps) Authed(r chi.Router, fn func(chi.Router)) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth(d.JWTSecret, d.roleLookup))
		fn(r)
	})
}

// ForRoles mounts routes for the listed roles only (401 anonymous, 403 other roles).
// Ownership inside the allowed area is still checked by services.
func (d Deps) ForRoles(r chi.Router, fn func(chi.Router), roles ...auth.Role) {
	d.Authed(r, func(r chi.Router) {
		r.Use(auth.RequireRole(roles...))
		fn(r)
	})
}

// NewRouter builds the full API router. One line per feature.
func NewRouter(d Deps) chi.Router {
	r := httpx.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterHealth(r, pinger(d))
		RegisterAuth(r, d)
		RegisterStudent(r, d)
		RegisterAchievements(r, d)
		RegisterUploads(r, d)
		RegisterReviews(r, d)
		RegisterEvents(r, d)
		RegisterAI(r, d)
		RegisterTeacher(r, d)
		RegisterStaff(r, d)
		RegisterDean(r, d)
		RegisterAdminUsers(r, d)
		RegisterImport(r, d)
		RegisterReports(r, d)
		RegisterSchedule(r, d)
		RegisterNotifications(r, d)
		RegisterStructure(r, d)
		RegisterSettings(r, d)
		RegisterRiskInsight(r, d)
		RegisterRecommend(r, d)
	})
	return r
}

// pinger avoids a typed-nil interface when no pool is configured.
func pinger(d Deps) Pinger {
	if d.DB == nil {
		return nil
	}
	return d.DB
}
