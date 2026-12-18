package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sps/internal/auth"
	"sps/internal/testutil"
)

type authEnv struct {
	app    *testutil.App
	router http.Handler
}

// newAuthEnv returns a router on a clean database with the minimal dataset (student, teacher, advisor, dean).
func newAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	app := testutil.NewApp(t)
	testutil.SeedMinimal(t, app)
	return &authEnv{app: app, router: NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret})}
}

func (e *authEnv) do(t *testing.T, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func (e *authEnv) login(t *testing.T, email, password string) *http.Cookie {
	t.Helper()
	w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"`+email+`","password":"`+password+`"}`)
	if w.Code != 200 {
		t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

type errBody struct {
	Error struct {
		Code   string            `json:"code"`
		Fields map[string]string `json:"fields"`
	} `json:"error"`
}

func decodeErr(t *testing.T, w *httptest.ResponseRecorder) errBody {
	t.Helper()
	var b errBody
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatalf("body %s", w.Body.String())
	}
	return b
}

func TestLoginSetsCookieAndReturnsUser(t *testing.T) {
	e := newAuthEnv(t)
	w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"Student@Demo.kz ","password":"demo1234"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var c *http.Cookie
	for _, ck := range w.Result().Cookies() {
		if ck.Name == auth.CookieName {
			c = ck
		}
	}
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure {
		t.Fatalf("cookie wrong: %+v", c)
	}
	var b struct {
		User struct {
			Email, FullName, Role, Locale, StudentNumber string
			Group                                        struct{ Name string }
		} `json:"user"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b.User.Email != "student@demo.kz" || b.User.Role != "STUDENT" || b.User.Locale != "ru" ||
		b.User.Group.Name != "IS-23-1" || b.User.StudentNumber != "S-001" {
		t.Fatalf("user %+v", b.User)
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Fatal("response leaks password data")
	}
}

func TestLoginFailuresLookTheSame(t *testing.T) {
	e := newAuthEnv(t)
	wrongPw := e.do(t, "POST", "/api/v1/auth/login", `{"email":"student@demo.kz","password":"nope"}`)
	noUser := e.do(t, "POST", "/api/v1/auth/login", `{"email":"ghost@demo.kz","password":"nope"}`)
	if wrongPw.Code != 401 || noUser.Code != 401 {
		t.Fatalf("statuses %d %d", wrongPw.Code, noUser.Code)
	}
	if wrongPw.Body.String() != noUser.Body.String() {
		t.Fatalf("responses differ:\n%s\n%s", wrongPw.Body.String(), noUser.Body.String())
	}
	if len(wrongPw.Result().Cookies()) != 0 {
		t.Fatal("cookie set on failed login")
	}
}

func TestLoginValidation(t *testing.T) {
	e := newAuthEnv(t)
	w := e.do(t, "POST", "/api/v1/auth/login", `{"email":""}`)
	b := decodeErr(t, w)
	if w.Code != 422 || b.Error.Code != "validation" || b.Error.Fields["email"] != "required" || b.Error.Fields["password"] != "required" {
		t.Fatalf("%d %+v", w.Code, b)
	}
	if w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"a","password":"b","extra":1}`); w.Code != 422 {
		t.Fatalf("unknown field accepted: %d", w.Code)
	}
}

func TestMutatingRequestNeedsJSONContentType(t *testing.T) {
	e := newAuthEnv(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("email=a&password=b"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	if w.Code != 422 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestMe(t *testing.T) {
	e := newAuthEnv(t)
	if w := e.do(t, "GET", "/api/v1/me", ""); w.Code != 401 {
		t.Fatalf("anonymous /me: %d", w.Code)
	}
	if w := e.do(t, "GET", "/api/v1/me", "", &http.Cookie{Name: auth.CookieName, Value: "garbage"}); w.Code != 401 {
		t.Fatalf("garbage cookie: %d", w.Code)
	}
	c := e.login(t, "dean@demo.kz", "demo1234")
	w := e.do(t, "GET", "/api/v1/me", "", c)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"role":"DEAN"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"group"`) {
		t.Fatal("a dean has no group")
	}
}

func TestMeForDeletedUser(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "dean@demo.kz", "demo1234")
	if _, err := e.app.DB.Exec(context.Background(), "delete from users where email = 'dean@demo.kz'"); err != nil {
		t.Fatal(err)
	}
	if w := e.do(t, "GET", "/api/v1/me", "", c); w.Code != 401 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestPatchMeLocale(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234")
	w := e.do(t, "PATCH", "/api/v1/me", `{"locale":"de"}`, c)
	b := decodeErr(t, w)
	if w.Code != 422 || b.Error.Fields["locale"] != "invalid" {
		t.Fatalf("%d %+v", w.Code, b)
	}
	w = e.do(t, "PATCH", "/api/v1/me", `{"locale":"kk"}`, c)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"locale":"kk"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if w := e.do(t, "GET", "/api/v1/me", "", c); !strings.Contains(w.Body.String(), `"locale":"kk"`) {
		t.Fatalf("locale not persisted: %s", w.Body.String())
	}
	if w := e.do(t, "PATCH", "/api/v1/me", `{"locale":"kk"}`); w.Code != 401 {
		t.Fatalf("anonymous patch: %d", w.Code)
	}
}

func TestChangePassword(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234")

	w := e.do(t, "POST", "/api/v1/me/password", `{"currentPassword":"wrong","newPassword":"newpass123"}`, c)
	if b := decodeErr(t, w); w.Code != 422 || b.Error.Fields["currentPassword"] != "invalid" {
		t.Fatalf("wrong current: %d %+v", w.Code, b)
	}
	w = e.do(t, "POST", "/api/v1/me/password", `{"currentPassword":"demo1234","newPassword":"short"}`, c)
	if b := decodeErr(t, w); w.Code != 422 || b.Error.Fields["newPassword"] != "invalid" {
		t.Fatalf("short new: %d %+v", w.Code, b)
	}
	if w := e.do(t, "POST", "/api/v1/me/password", `{"currentPassword":"demo1234","newPassword":"newpass123"}`, c); w.Code != 204 {
		t.Fatalf("change: %d %s", w.Code, w.Body.String())
	}
	if w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"student@demo.kz","password":"demo1234"}`); w.Code != 401 {
		t.Fatalf("old password still works: %d", w.Code)
	}
	e.login(t, "student@demo.kz", "newpass123")
}

func TestLogoutClearsCookie(t *testing.T) {
	e := newAuthEnv(t)
	if w := e.do(t, "POST", "/api/v1/auth/logout", ""); w.Code != 401 {
		t.Fatalf("anonymous logout: %d", w.Code)
	}
	c := e.login(t, "student@demo.kz", "demo1234")
	w := e.do(t, "POST", "/api/v1/auth/logout", "", c)
	if w.Code != 204 {
		t.Fatalf("status %d", w.Code)
	}
	cleared := false
	for _, ck := range w.Result().Cookies() {
		if ck.Name == auth.CookieName && ck.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("session cookie not cleared")
	}
}

func TestLoginRateLimit(t *testing.T) {
	e := newAuthEnv(t)
	body := `{"email":"student@demo.kz","password":"nope"}`
	for i := 1; i <= 10; i++ {
		if w := e.do(t, "POST", "/api/v1/auth/login", body); w.Code != 401 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	w := e.do(t, "POST", "/api/v1/auth/login", body)
	if b := decodeErr(t, w); w.Code != 429 || b.Error.Code != "rate_limited" {
		t.Fatalf("11th attempt: %d %+v", w.Code, b)
	}
}

func TestPasswordLongerThan72BytesIsAValidationError(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234")
	long := strings.Repeat("a", 73)
	w := e.do(t, "POST", "/api/v1/me/password", `{"currentPassword":"demo1234","newPassword":"`+long+`"}`, c)
	if b := decodeErr(t, w); w.Code != 422 || b.Error.Fields["newPassword"] != "too_long" {
		t.Fatalf("%d %+v", w.Code, b)
	}
}

func TestPasswordChangeIsRateLimitedPerUser(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234")
	body := `{"currentPassword":"wrong","newPassword":"newpass123"}`
	for i := 1; i <= 5; i++ {
		if w := e.do(t, "POST", "/api/v1/me/password", body, c); w.Code != 422 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	if w := e.do(t, "POST", "/api/v1/me/password", body, c); w.Code != 429 {
		t.Fatalf("6th attempt: %d", w.Code)
	}
	// another user is not affected
	d := e.login(t, "dean@demo.kz", "demo1234")
	if w := e.do(t, "POST", "/api/v1/me/password", body, d); w.Code != 422 {
		t.Fatalf("other user: %d", w.Code)
	}
}

func TestAuthResponsesAreNotCacheable(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234")
	w := e.do(t, "GET", "/api/v1/me", "", c)
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
}

func TestRoleChangeTakesEffectImmediately(t *testing.T) {
	e := newAuthEnv(t)
	c := e.login(t, "student@demo.kz", "demo1234") // token says STUDENT
	if _, err := e.app.DB.Exec(context.Background(), "update users set role = 'DEAN' where email = 'student@demo.kz'"); err != nil {
		t.Fatal(err)
	}
	w := e.do(t, "GET", "/api/v1/me", "", c)
	if !strings.Contains(w.Body.String(), `"role":"DEAN"`) {
		t.Fatalf("the role is read from the database: %s", w.Body.String())
	}
}

func TestInactiveUserCannotSignInAndSessionStops(t *testing.T) {
	e := newAuthEnv(t)
	cookie := e.login(t, "student@demo.kz", "demo1234")
	if w := e.do(t, "GET", "/api/v1/me", "", cookie); w.Code != 200 {
		t.Fatalf("me before deactivation: %d", w.Code)
	}
	if _, err := e.app.DB.Exec(context.Background(), `update users set is_active = false where email = 'student@demo.kz'`); err != nil {
		t.Fatal(err)
	}
	// the existing cookie is rejected on the next request
	if w := e.do(t, "GET", "/api/v1/me", "", cookie); w.Code != 401 {
		t.Fatalf("me with old cookie: %d", w.Code)
	}
	// and a fresh login looks like a wrong password
	w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"student@demo.kz","password":"demo1234"}`)
	if w.Code != 401 || len(w.Result().Cookies()) != 0 {
		t.Fatalf("login of inactive user: %d", w.Code)
	}
	ghost := e.do(t, "POST", "/api/v1/auth/login", `{"email":"ghost@demo.kz","password":"demo1234"}`)
	if w.Body.String() != ghost.Body.String() {
		t.Fatal("inactive user is distinguishable from an unknown one")
	}
	// reactivation restores access
	if _, err := e.app.DB.Exec(context.Background(), `update users set is_active = true where email = 'student@demo.kz'`); err != nil {
		t.Fatal(err)
	}
	e.login(t, "student@demo.kz", "demo1234")
}
