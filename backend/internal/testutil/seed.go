package testutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sps/internal/auth"
	"sps/internal/seed"
)

// JWTSecret is the signing secret used by test routers.
var JWTSecret = []byte("test-secret")

// DemoPassword is the password of every user created by SeedMinimal.
const DemoPassword = "demo1234"

// Minimal is the small dataset created by SeedMinimal.
type Minimal struct {
	FacultyID, GroupID                                  string
	StudentID, TeacherID, AdvisorID, DeanID             string
	StudentEmail, TeacherEmail, AdvisorEmail, DeanEmail string
}

// SeedMinimal empties the people tables and inserts a faculty, a group IS-23-1 with its advisor,
// and one user per role (student@demo.kz, teacher@demo.kz, advisor@demo.kz, dean@demo.kz).
func SeedMinimal(t *testing.T, a *App) Minimal {
	t.Helper()
	a.Truncate(t, "users", "faculties", "semesters", "subjects", "grade_scale", "achievement_points", "settings", "events", "files")
	if err := seed.InsertReference(context.Background(), a.DB); err != nil {
		t.Fatalf("seed reference data: %v", err)
	}
	hash, err := auth.HashPassword(DemoPassword)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	m := Minimal{StudentEmail: "student@demo.kz", TeacherEmail: "teacher@demo.kz", AdvisorEmail: "advisor@demo.kz", DeanEmail: "dean@demo.kz"}
	scan := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := a.DB.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := a.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	user := func(email, name string, role auth.Role) string {
		var id string
		scan(&id, "insert into users (email, password_hash, full_name, role) values ($1, $2, $3, $4) returning id", email, hash, name, string(role))
		return id
	}
	scan(&m.FacultyID, "insert into faculties (name) values ('Information Technology') returning id")
	m.DeanID = user(m.DeanEmail, "Dean Demo", auth.RoleDean)
	m.AdvisorID = user(m.AdvisorEmail, "Advisor Demo", auth.RoleAdvisor)
	m.TeacherID = user(m.TeacherEmail, "Teacher Demo", auth.RoleTeacher)
	m.StudentID = user(m.StudentEmail, "Student Demo", auth.RoleStudent)
	scan(&m.GroupID, "insert into groups (name, faculty_id, course, advisor_id) values ('IS-23-1', $1, 2, $2) returning id", m.FacultyID, m.AdvisorID)
	exec("insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, 'S-001', 2023)", m.StudentID, m.GroupID)
	exec("insert into teacher_profiles (user_id, faculty_id, position) values ($1, $2, 'Senior lecturer')", m.TeacherID, m.FacultyID)
	return m
}

// UserID returns the id of the minimal-dataset user with the given role.
func (m Minimal) UserID(role auth.Role) string {
	switch role {
	case auth.RoleStudent:
		return m.StudentID
	case auth.RoleTeacher:
		return m.TeacherID
	case auth.RoleAdvisor:
		return m.AdvisorID
	default:
		return m.DeanID
	}
}

// LoginAs returns a session cookie for the user of the given role without going through /auth/login
// (so the login rate limiter is not involved).
func LoginAs(t *testing.T, m Minimal, role auth.Role) *http.Cookie {
	t.Helper()
	tok, err := auth.IssueToken(JWTSecret, m.UserID(role), role, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: tok}
}

// DoJSON sends a request (JSON body when non-empty) with optional cookies and returns the recorder.
func DoJSON(t *testing.T, h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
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
	h.ServeHTTP(w, req)
	return w
}

// CookieFor returns a session cookie for any existing user, found by email (works with the full seed too).
func CookieFor(t *testing.T, a *App, email string) *http.Cookie {
	t.Helper()
	var id, role string
	if err := a.DB.QueryRow(context.Background(), "select id, role::text from users where email = $1", email).Scan(&id, &role); err != nil {
		t.Fatalf("user %s: %v", email, err)
	}
	tok, err := auth.IssueToken(JWTSecret, id, auth.Role(role), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: tok}
}
