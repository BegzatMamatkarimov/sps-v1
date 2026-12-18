package seed

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
)

// ErrEmailTaken is returned by CreateDean when the address already has an account.
var ErrEmailTaken = errors.New("an account with this email already exists")

// Reference inserts only the reference data (grade scale, points table, settings). It never deletes
// anything, so it is safe in production and can run on every deploy.
func Reference(ctx context.Context, pool *pgxpool.Pool) error {
	return InsertReference(ctx, pool)
}

// CreateDean creates the first administrator of a production database. An administrator password needs
// 12 to 72 bytes (72 is the bcrypt limit) and must not be blank.
func CreateDean(ctx context.Context, pool *pgxpool.Pool, email, fullName, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		return fmt.Errorf("invalid email %q", email)
	}
	if fullName == "" {
		return errors.New("full name is required")
	}
	if len(password) < 12 || len(password) > 72 || strings.TrimSpace(password) == "" {
		return errors.New("password must be 12 to 72 bytes and not blank")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	tag, err := pool.Exec(ctx, `insert into users (email, password_hash, full_name, role)
		values ($1, $2, $3, 'DEAN') on conflict (email) do nothing`, email, hash, fullName)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrEmailTaken
	}
	return nil
}
