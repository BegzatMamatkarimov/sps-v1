package store_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/store"
)

// scratchDB creates an empty throwaway database next to TEST_DATABASE_URL so that migrating up and
// down does not disturb tests of other packages running in parallel on the shared test database.
func scratchDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("TEST_DATABASE_URL is not set: skipping migration test")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	name := fmt.Sprintf("sps_mig_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "create database "+name); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("create scratch database: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	pool, err := store.NewPool(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(ctx, "drop database if exists "+name+" with (force)")
		_ = admin.Close(ctx)
	})
	return pool
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func tableCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	err := pool.QueryRow(context.Background(),
		"select count(*) from information_schema.tables where table_schema='public' and table_name <> 'goose_db_version'").Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrationsApplyAndRollBack(t *testing.T) {
	pool := scratchDB(t)
	ctx := context.Background()

	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatalf("up: %v", err)
	}
	if n := tableCount(t, pool); n != 22 {
		t.Fatalf("expected 22 tables after up, got %d", n)
	}
	if err := store.MigrateDownTo(ctx, pool, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if n := tableCount(t, pool); n != 0 {
		t.Fatalf("expected no tables after full rollback, got %d", n)
	}
	var enums int
	if err := pool.QueryRow(ctx, "select count(*) from pg_type where typtype='e'").Scan(&enums); err != nil {
		t.Fatal(err)
	}
	if enums != 0 {
		t.Fatalf("expected no enum types after full rollback, got %d", enums)
	}
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

func TestOneCurrentSemester(t *testing.T) {
	pool := scratchDB(t)
	if err := store.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	const ins = "insert into semesters (name, start_date, end_date, is_current) values ($1, '2025-09-01', '2026-01-31', $2)"
	mustExec(t, pool, ins, "S1", true)
	mustExec(t, pool, ins, "S0", false)
	_, err := pool.Exec(context.Background(), ins, "S2", true)
	var pgErr *pgconn.PgError
	if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected unique violation for a second current semester, got %v", err)
	}
}

func TestAchievementDeleteCascadesToHackathonDetails(t *testing.T) {
	pool := scratchDB(t)
	ctx := context.Background()
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var uid, aid string
	if err := pool.QueryRow(ctx,
		"insert into users (email, password_hash, full_name, role) values ('a@b.kz', 'x', 'A B', 'STUDENT') returning id").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx,
		"insert into achievements (student_id, type, title, date, level) values ($1, 'HACKATHON', 'T', '2025-10-10', 'PRIZE') returning id", uid).Scan(&aid); err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool, "insert into hackathon_details (achievement_id, team_name, project_name) values ($1, 'Team', 'Proj')", aid)
	mustExec(t, pool, "delete from achievements where id = $1", aid)
	var n int
	if err := pool.QueryRow(ctx, "select count(*) from hackathon_details").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("hackathon_details not deleted with its achievement: %d rows", n)
	}
}

func TestConstraints(t *testing.T) {
	pool := scratchDB(t)
	ctx := context.Background()
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, sql string }{
		{"uppercase email", "insert into users (email, password_hash, full_name, role) values ('A@B.KZ', 'x', 'n', 'STUDENT')"},
		{"bad locale", "insert into users (email, password_hash, full_name, role, locale) values ('a@b.kz', 'x', 'n', 'STUDENT', 'de')"},
		{"course out of range", "insert into faculties (name) values ('F'); insert into groups (name, faculty_id, course) select 'G', id, 5 from faculties"},
		{"credits out of range", "insert into subjects (code, name, credits) values ('C', 'N', 11)"},
	}
	for _, c := range cases {
		if _, err := pool.Exec(ctx, c.sql); err == nil {
			t.Errorf("%s: expected a constraint violation", c.name)
		}
	}
}
