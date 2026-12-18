package handler

import (
	"net/http"
	"testing"

	"sps/internal/auth"
	"sps/internal/testutil"
)

// rbacRow is one endpoint of the access matrix (docs/api.md#access). Features append rows in their own
// rbac_<feature>_test.go files from an init func.
type rbacRow struct {
	Method string
	Path   string
	Body   string // JSON body, if the endpoint needs one to reach the access check
	Want   map[string]int
}

const anon = "ANON"

var rbacRows []rbacRow

// allAuthed expects the same status for every authenticated role; anonymous gets anonStatus.
func allAuthed(anonStatus, status int) map[string]int {
	return map[string]int{
		anon:                     anonStatus,
		string(auth.RoleStudent): status,
		string(auth.RoleTeacher): status,
		string(auth.RoleAdvisor): status,
		string(auth.RoleDean):    status,
	}
}

// onlyRoles expects `ok` for the listed roles and 403 for the other authenticated roles; anonymous gets 401.
func onlyRoles(ok int, roles ...auth.Role) map[string]int {
	want := allAuthed(http.StatusUnauthorized, http.StatusForbidden)
	for _, r := range roles {
		want[string(r)] = ok
	}
	return want
}

// TestRBACMatrix runs every registered row for anonymous, STUDENT, TEACHER, ADVISOR and DEAN.
func TestRBACMatrix(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	router := NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})

	actors := []string{anon, string(auth.RoleStudent), string(auth.RoleTeacher), string(auth.RoleAdvisor), string(auth.RoleDean)}
	for _, row := range rbacRows {
		for _, who := range actors {
			want, ok := row.Want[who]
			if !ok {
				t.Errorf("%s %s: no expectation for %s", row.Method, row.Path, who)
				continue
			}
			t.Run(row.Method+" "+row.Path+" as "+who, func(t *testing.T) {
				var cookies []*http.Cookie
				if who != anon {
					cookies = append(cookies, testutil.LoginAs(t, m, auth.Role(who)))
				}
				w := testutil.DoJSON(t, router, row.Method, row.Path, row.Body, cookies...)
				if w.Code != want {
					t.Fatalf("got %d, want %d (%s)", w.Code, want, w.Body.String())
				}
			})
		}
	}
}
