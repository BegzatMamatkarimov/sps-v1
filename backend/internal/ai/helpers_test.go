package ai

import (
	"context"
	"testing"

	"sps/internal/auth"
	"sps/internal/store"
	"sps/internal/testutil"
)

func storeQueries(app *testutil.App) *store.Queries { return store.New(app.DB) }

func actorByEmail(t *testing.T, app *testutil.App, email string, role auth.Role) auth.Actor {
	t.Helper()
	var id string
	if err := app.DB.QueryRow(context.Background(), "select id from users where email = $1", email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return auth.Actor{UserID: id, Role: role}
}
