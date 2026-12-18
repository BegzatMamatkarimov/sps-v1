package httpx

import (
	"errors"
	"net/http"
	"regexp"
)

// Typed errors returned by services and mapped to the JSON format of docs/api.md#conventions.
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrRateLimited  = errors.New("rate limited")
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID reports whether s is a canonical UUID; path ids that are not are answered with 404.
func IsUUID(s string) bool { return uuidRe.MatchString(s) }

// ErrValidation (return it by value, not by pointer) carries per-field error codes (required, invalid, too_long, out_of_range).
type ErrValidation struct {
	Fields map[string]string
}

func (e ErrValidation) Error() string { return "validation failed" }

// Mapped returns the HTTP status and error code for err.
func Mapped(err error) (status int, code string) {
	var v ErrValidation
	switch {
	case errors.As(err, &v):
		return http.StatusUnprocessableEntity, "validation"
	case errors.Is(err, ErrUnauthorized):
		return http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden, "forbidden"
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, ErrConflict):
		return http.StatusConflict, "conflict"
	case errors.Is(err, ErrRateLimited):
		return http.StatusTooManyRequests, "rate_limited"
	default:
		return http.StatusInternalServerError, "internal"
	}
}

// ConflictError is a 409 that tells which children block the operation (counts by kind, zero counts omitted).
type ConflictError struct {
	Blockers map[string]int
}

func (e ConflictError) Error() string   { return "conflict" }
func (e ConflictError) Is(t error) bool { return t == ErrConflict }

// Blocked returns a ConflictError for the non-zero counts, or nil when nothing blocks.
func Blocked(counts map[string]int) error {
	b := map[string]int{}
	for k, n := range counts {
		if n > 0 {
			b[k] = n
		}
	}
	if len(b) == 0 {
		return nil
	}
	return ConflictError{Blockers: b}
}
