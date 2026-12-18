package testutil

import (
	"context"
	"testing"
)

func TestNewAppSmoke(t *testing.T) {
	app := NewApp(t)
	var n int
	if err := app.DB.QueryRow(context.Background(), "select count(*) from pg_extension where extname='pgcrypto'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("pgcrypto not installed by migration 0001")
	}
}
