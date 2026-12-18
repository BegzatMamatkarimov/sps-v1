package seed_test

import (
	"context"
	"errors"
	"testing"

	"sps/internal/auth"
	"sps/internal/seed"
	"sps/internal/testutil"
)

func TestReferenceIsIdempotentAndKeepsEdits(t *testing.T) {
	app := testutil.NewApp(t)
	ctx := context.Background()
	app.Truncate(t, "users", "grade_scale", "achievement_points", "settings")
	for i := 0; i < 2; i++ {
		if err := seed.Reference(ctx, app.DB); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
	}
	for sql, want := range map[string]int{
		"select count(*) from grade_scale":        12,
		"select count(*) from achievement_points": 20,
		"select count(*) from settings":           6,
		"select count(*) from users":              0,
	} {
		if got := count(t, app, sql); got != want {
			t.Errorf("%s: got %d, want %d", sql, got, want)
		}
	}
	if _, err := app.DB.Exec(ctx, `update settings set value = '{"rk1":0.2,"rk2":0.2,"exam":0.6}'::jsonb where key = 'score_weights'`); err != nil {
		t.Fatal(err)
	}
	if err := seed.Reference(ctx, app.DB); err != nil {
		t.Fatal(err)
	}
	// a dean who moved a boundary of the scale and removed a points row must not get the defaults back on deploy
	if _, err := app.DB.Exec(ctx, `update grade_scale set min_score = 88 where min_score = 90`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB.Exec(ctx, `delete from achievement_points where type = 'SPORT' and level = 'PARTICIPANT'`); err != nil {
		t.Fatal(err)
	}
	if err := seed.Reference(ctx, app.DB); err != nil {
		t.Fatal(err)
	}
	if got := count(t, app, "select count(*) from grade_scale where min_score = 90"); got != 0 {
		t.Fatalf("the default boundary 90 came back after the dean moved it to 88")
	}
	if got := count(t, app, "select count(*) from grade_scale"); got != 12 {
		t.Fatalf("grade_scale has %d rows, want 12", got)
	}
	if got := count(t, app, "select count(*) from achievement_points"); got != 19 {
		t.Fatalf("achievement_points has %d rows, want 19 (one was deleted on purpose)", got)
	}
	var exam float64
	if err := app.DB.QueryRow(ctx, `select (value->>'exam')::float from settings where key = 'score_weights'`).Scan(&exam); err != nil || exam != 0.6 {
		t.Fatalf("an edited setting must survive a re-run: %v %v", exam, err)
	}
}

func TestCreateDean(t *testing.T) {
	app := testutil.NewApp(t)
	ctx := context.Background()
	app.Truncate(t, "users")

	if err := seed.CreateDean(ctx, app.DB, " Dean@Univ.KZ ", "Айгуль Сериккызы", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	var email, role, hash string
	if err := app.DB.QueryRow(ctx, "select email, role::text, password_hash from users").Scan(&email, &role, &hash); err != nil {
		t.Fatal(err)
	}
	if email != "dean@univ.kz" || role != "DEAN" || !auth.CheckPassword(hash, "correct-horse-battery") {
		t.Fatalf("got %q %q", email, role)
	}
	if err := seed.CreateDean(ctx, app.DB, "dean@univ.kz", "Other", "another-long-pass-1"); !errors.Is(err, seed.ErrEmailTaken) {
		t.Fatalf("a second account with the same email: %v", err)
	}
	for name, args := range map[string][3]string{
		"bad email":        {"not-an-email", "Name", "longenough-pass"},
		"empty name":       {"a@b.kz", "  ", "longenough-pass"},
		"short password":   {"a@b.kz", "Name", "eleven-char"},
		"blank password":   {"a@b.kz", "Name", "            "},
		"no dot in domain": {"a@localhost", "Name", "longenough-pass"},
		"display name":     {"Dean <a@b.kz>", "Name", "longenough-pass"},
		"long password":    {"a@b.kz", "Name", string(make([]byte, 73))},
	} {
		if err := seed.CreateDean(ctx, app.DB, args[0], args[1], args[2]); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if got := count(t, app, "select count(*) from users"); got != 1 {
		t.Fatalf("invalid input must not create users, got %d", got)
	}
}
