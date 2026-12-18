// Package service holds use-cases: load via store, call domain, enforce ownership.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// TokenTTL is the lifetime of a session token (architecture.md#auth).
const TokenTTL = 7 * 24 * time.Hour

type Group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// User is the API shape of the current user (api.md#shared-types).
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	FullName      string    `json:"fullName"`
	Role          auth.Role `json:"role"`
	Locale        string    `json:"locale"`
	Group         *Group    `json:"group,omitempty"`
	StudentNumber *string   `json:"studentNumber,omitempty"`
}

type Auth struct {
	q         *store.Queries
	secret    []byte
	dummyHash string
}

func NewAuth(q *store.Queries, secret []byte) *Auth {
	// Compared against when the email is unknown, so that case costs the same as a wrong password.
	dummy, _ := auth.HashPassword("dummy-password")
	return &Auth{q: q, secret: secret, dummyHash: dummy}
}

// Login checks the credentials and returns the user and a session token.
// Unknown email and wrong password give the same error, and cost the same time.
func (s *Auth) Login(ctx context.Context, email, password string) (User, string, error) {
	row, err := s.q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		auth.CheckPassword(s.dummyHash, password)
		return User{}, "", httpx.ErrUnauthorized
	}
	if err != nil {
		return User{}, "", err
	}
	if !auth.CheckPassword(row.PasswordHash, password) {
		return User{}, "", httpx.ErrUnauthorized
	}
	role := auth.Role(row.Role)
	tok, err := auth.IssueToken(s.secret, row.ID, role, TokenTTL)
	if err != nil {
		return User{}, "", err
	}
	return toUser(row.ID, row.Email, row.FullName, role, row.Locale, row.GroupID, row.GroupName, row.StudentNumber), tok, nil
}

// Me returns the actor's own profile.
func (s *Auth) Me(ctx context.Context, a auth.Actor) (User, error) {
	row, err := s.q.GetUserByID(ctx, a.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, httpx.ErrUnauthorized // the account is gone: the session is no longer valid
	}
	if err != nil {
		return User{}, err
	}
	return toUser(row.ID, row.Email, row.FullName, auth.Role(row.Role), row.Locale, row.GroupID, row.GroupName, row.StudentNumber), nil
}

// UpdateLocale changes the actor's interface language.
func (s *Auth) UpdateLocale(ctx context.Context, a auth.Actor, locale string) (User, error) {
	n, err := s.q.UpdateUserLocale(ctx, store.UpdateUserLocaleParams{ID: a.UserID, Locale: locale})
	if err != nil {
		return User{}, err
	}
	if n == 0 {
		return User{}, httpx.ErrUnauthorized
	}
	return s.Me(ctx, a)
}

// ChangePassword requires the current password.
func (s *Auth) ChangePassword(ctx context.Context, a auth.Actor, current, next string) error {
	hash, err := s.q.GetPasswordHash(ctx, a.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	if !auth.CheckPassword(hash, current) {
		return httpx.ErrValidation{Fields: map[string]string{"currentPassword": "invalid"}}
	}
	newHash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	_, err = s.q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{ID: a.UserID, PasswordHash: newHash})
	return err
}

func toUser(id, email, fullName string, role auth.Role, locale string, groupID, groupName, studentNumber *string) User {
	u := User{ID: id, Email: email, FullName: fullName, Role: role, Locale: locale, StudentNumber: studentNumber}
	if groupID != nil && groupName != nil {
		u.Group = &Group{ID: *groupID, Name: *groupName}
	}
	return u
}
