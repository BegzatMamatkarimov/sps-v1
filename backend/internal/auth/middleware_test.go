package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// testLookup is the "database": the current role of each user id.
func testLookup(_ context.Context, id string) (Role, error) {
	switch id {
	case "u-student", "demoted":
		return RoleStudent, nil
	case "u-advisor":
		return RoleAdvisor, nil
	case "u-dean", "promoted":
		return RoleDean, nil
	}
	return "", ErrUnknownUser
}

func serve(h http.Handler, cookie string) int {
	r := httptest.NewRequest("GET", "/", nil)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestRequireAuthAndRole(t *testing.T) {
	var seen Actor
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, found := ActorFrom(r.Context())
		if !found {
			t.Error("actor missing in context")
		}
		seen = a
		w.WriteHeader(http.StatusNoContent)
	})
	h := RequireAuth(secret, testLookup)(RequireRole(RoleAdvisor, RoleDean)(ok))

	tok := func(id string, tokenRole Role) string {
		s, _ := IssueToken(secret, id, tokenRole, time.Hour)
		return s
	}
	cases := []struct {
		name   string
		cookie string
		want   int
	}{
		{"anonymous", "", 401},
		{"garbage", "x.y.z", 401},
		{"student", tok("u-student", RoleStudent), 403},
		{"advisor", tok("u-advisor", RoleAdvisor), 204},
		{"dean", tok("u-dean", RoleDean), 204},
		{"deleted account", tok("gone", RoleDean), 401},
		{"role raised after the token was issued", tok("promoted", RoleStudent), 204},
		{"role lowered after the token was issued", tok("demoted", RoleDean), 403},
	}
	for _, c := range cases {
		if got := serve(h, c.cookie); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	serve(h, tok("promoted", RoleStudent))
	if seen.Role != RoleDean {
		t.Errorf("actor role comes from the database, got %q", seen.Role)
	}
}

func TestRequireRoleWithoutAuthIs401(t *testing.T) {
	h := RequireRole(RoleDean)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	if got := serve(h, ""); got != 401 {
		t.Fatalf("got %d", got)
	}
}
