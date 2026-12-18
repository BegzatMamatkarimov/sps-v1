package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"sps/internal/testutil"
)

type failPinger struct{}

func (failPinger) Ping(context.Context) error { return errors.New("connection refused") }

func TestHealthPingFails(t *testing.T) {
	r := chi.NewRouter()
	RegisterHealth(r, failPinger{})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 503 {
		t.Fatalf("status %d", w.Code)
	}
	var b map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	if b["db"] != "down" {
		t.Fatalf("body %v", b)
	}
}

func getHealth(t *testing.T, d Deps) (int, map[string]string) {
	t.Helper()
	w := httptest.NewRecorder()
	NewRouter(d).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/health", nil))
	var b map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatalf("body %s", w.Body.String())
	}
	return w.Code, b
}

func TestHealthDBUp(t *testing.T) {
	app := testutil.NewApp(t)
	code, b := getHealth(t, Deps{DB: app.DB})
	if code != 200 || b["status"] != "ok" || b["db"] != "ok" {
		t.Fatalf("got %d %v", code, b)
	}
}

func TestHealthDBDown(t *testing.T) {
	w := httptest.NewRecorder()
	r := NewRouter(Deps{})
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/health", nil))
	if w.Code != 503 {
		t.Fatalf("status %d", w.Code)
	}
	var b map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	if b["db"] != "down" {
		t.Fatalf("body %v", b)
	}
}
