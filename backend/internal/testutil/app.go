// Package testutil provides helpers for tests that need a real PostgreSQL.
package testutil

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/store"
)

var (
	setupOnce sync.Once
	setupURL  string
	setupErr  error
)

// App is a test application: a pool connected to a per-package database with migrations applied.
type App struct {
	DB *pgxpool.Pool
}

// NewApp connects to a database private to the calling test package (created from TEST_DATABASE_URL
// on first use), runs migrations once per package, and skips the test when the variable is empty.
// Packages therefore never truncate each other's data when `go test ./...` runs them in parallel.
func NewApp(t *testing.T) *App {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set: skipping database test (see .env.example)")
	}
	ctx := context.Background()
	setupOnce.Do(func() { setupURL, setupErr = prepare(ctx, base) })
	if setupErr != nil {
		t.Fatalf("prepare test database: %v", setupErr)
	}
	pool, err := store.NewPool(ctx, setupURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return &App{DB: pool}
}

var nonIdent = regexp.MustCompile(`[^a-z0-9]+`)

// dbName derives the database name from the package directory (go test runs in it).
func dbName() string {
	wd, _ := os.Getwd()
	parts := strings.Split(filepath.ToSlash(wd), "/")
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return "sps_t_" + strings.Trim(nonIdent.ReplaceAllString(strings.ToLower(strings.Join(parts, "_")), "_"), "_")
}

func prepare(ctx context.Context, base string) (string, error) {
	name := dbName()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		return "", err
	}
	defer func() { _ = admin.Close(ctx) }()

	// Serialize creation between test binaries starting at the same time.
	if _, err := admin.Exec(ctx, "select pg_advisory_lock(7283462)"); err != nil {
		return "", err
	}
	defer func() { _, _ = admin.Exec(context.Background(), "select pg_advisory_unlock(7283462)") }()

	var exists bool
	if err := admin.QueryRow(ctx, "select exists(select 1 from pg_database where datname = $1)", name).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		if _, err := admin.Exec(ctx, "create database "+pgx.Identifier{name}.Sanitize()); err != nil {
			return "", err
		}
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u.Path = "/" + name
	pool, err := store.NewPool(ctx, u.String())
	if err != nil {
		return "", err
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return "", err
	}
	return u.String(), nil
}

// Truncate empties the given tables (and everything that references them).
func (a *App) Truncate(t *testing.T, tables ...string) {
	t.Helper()
	if _, err := a.DB.Exec(context.Background(), "truncate "+strings.Join(tables, ", ")+" restart identity cascade"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
