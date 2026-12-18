package auth

import (
	"context"
	"errors"
	"net/http"

	"sps/internal/httpx"
)

// CookieName is the session cookie holding the JWT.
const CookieName = "sps_session"

type ctxKey struct{}

// WithActor stores the actor in the context.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

// ActorFrom returns the actor set by RequireAuth.
func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(ctxKey{}).(Actor)
	return a, ok
}

// RoleLookup returns the current role of a user, or ErrUnknownUser when the account no longer exists.
type RoleLookup func(ctx context.Context, userID string) (Role, error)

// ErrUnknownUser is returned by a RoleLookup for a deleted account.
var ErrUnknownUser = errors.New("unknown user")

// RequireAuth parses the session cookie, loads the user's current role (so role changes and deleted
// accounts take effect at once, not when the token expires) and puts the actor in the request context;
// otherwise 401.
func RequireAuth(secret []byte, lookup RoleLookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(CookieName)
			if err != nil {
				httpx.RespondError(w, r, httpx.ErrUnauthorized)
				return
			}
			a, err := ParseToken(secret, c.Value)
			if err != nil {
				httpx.RespondError(w, r, httpx.ErrUnauthorized)
				return
			}
			role, err := lookup(r.Context(), a.UserID)
			if errors.Is(err, ErrUnknownUser) {
				httpx.RespondError(w, r, httpx.ErrUnauthorized)
				return
			}
			if err != nil {
				httpx.RespondError(w, r, err)
				return
			}
			a.Role = role
			next.ServeHTTP(w, r.WithContext(WithActor(r.Context(), a)))
		})
	}
}

// RequireRole allows only the listed roles (403 otherwise). It must run after RequireAuth.
func RequireRole(roles ...Role) func(http.Handler) http.Handler {
	allowed := make(map[Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a, ok := ActorFrom(r.Context())
			if !ok {
				httpx.RespondError(w, r, httpx.ErrUnauthorized)
				return
			}
			if !allowed[a.Role] {
				httpx.RespondError(w, r, httpx.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
