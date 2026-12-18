package handler

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"sps/internal/testutil"
)

var uuidSegment = regexp.MustCompile(`/[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// routeKey turns a matrix row or a registered pattern into "METHOD /path/{id}": query strings are
// dropped and every UUID (the placeholder ids of the matrix) becomes {id}.
func routeKey(method, path string) string {
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	return method + " " + uuidSegment.ReplaceAllString(path, "/{id}")
}

// TestEveryRouteHasAMatrixRow compares the router with the access matrix (docs/api.md#access): a route
// without a row is an endpoint nobody checked for roles, a row without a route is a stale expectation.
func TestEveryRouteHasAMatrixRow(t *testing.T) {
	router := NewRouter(Deps{JWTSecret: testutil.JWTSecret})
	registered := map[string]bool{}
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		registered[routeKey(method, strings.TrimSuffix(route, "/"))] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, row := range rbacRows {
		covered[routeKey(row.Method, row.Path)] = true
	}
	var missing, stale []string
	for k := range registered {
		if !covered[k] {
			missing = append(missing, k)
		}
	}
	for k := range covered {
		if !registered[k] {
			stale = append(stale, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	if len(missing) > 0 {
		t.Errorf("routes without a row in the access matrix:\n  %s", strings.Join(missing, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("matrix rows without a registered route:\n  %s", strings.Join(stale, "\n  "))
	}
	if len(registered) < 40 {
		t.Errorf("only %d routes found: the walker lost part of the router", len(registered))
	}
}
