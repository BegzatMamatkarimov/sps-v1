package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Respond writes v as JSON with the given status.
func Respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	// Blockers names the children that stop a delete (409): {"students":12,"offerings":3}.
	Blockers map[string]int `json:"blockers,omitempty"`
}

// RespondError maps err to the standard error JSON. Internal errors are logged, not leaked.
func RespondError(w http.ResponseWriter, r *http.Request, err error) {
	status, code := Mapped(err)
	p := errorPayload{Code: code, Message: err.Error()}
	var v ErrValidation
	if errors.As(err, &v) {
		p.Fields = v.Fields
	}
	var c ConflictError
	if errors.As(err, &c) {
		p.Blockers = c.Blockers
	}
	if status == http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "internal error", "err", err, "path", r.URL.Path)
		p.Message = "internal error"
	}
	Respond(w, status, errorBody{Error: p})
}
