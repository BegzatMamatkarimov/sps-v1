package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Role mirrors the user_role enum.
type Role string

const (
	RoleStudent Role = "STUDENT"
	RoleTeacher Role = "TEACHER"
	RoleAdvisor Role = "ADVISOR"
	RoleDean    Role = "DEAN"
)

// Actor is the authenticated caller; every service method receives it and checks ownership.
type Actor struct {
	UserID string
	Role   Role
}

// ErrInvalidToken is returned for any token that is malformed, tampered, expired or uses another algorithm.
var ErrInvalidToken = errors.New("invalid token")

type claims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

// IssueToken signs an HS256 JWT with sub, role and exp.
func IssueToken(secret []byte, userID string, role Role, ttl time.Duration) (string, error) {
	now := time.Now()
	c := claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
}

// ParseToken validates the signature (HS256 only) and expiry and returns the actor.
func ParseToken(secret []byte, token string) (Actor, error) {
	var c claims
	t, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !t.Valid || c.Subject == "" || !validRole(c.Role) {
		return Actor{}, ErrInvalidToken
	}
	return Actor{UserID: c.Subject, Role: c.Role}, nil
}

func validRole(r Role) bool {
	switch r {
	case RoleStudent, RoleTeacher, RoleAdvisor, RoleDean:
		return true
	}
	return false
}
