package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report errors under the JSON field name, as the SPA sees it.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	// bcrypt only accepts passwords up to 72 bytes; `maxbytes=N` counts bytes, not characters.
	_ = v.RegisterValidation("maxbytes", func(fl validator.FieldLevel) bool {
		n, err := strconv.Atoi(fl.Param())
		return err == nil && len(fl.Field().String()) <= n
	})
	return v
}

// Decode reads a JSON body into dst and validates it with `validate` struct tags.
// Failures become ErrValidation with field codes: required, invalid, too_long, out_of_range.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return ErrValidation{Fields: map[string]string{"body": "invalid"}}
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return ErrValidation{Fields: map[string]string{"body": "too_long"}}
		}
		return ErrValidation{Fields: map[string]string{"body": "invalid"}}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) { // nothing may follow the JSON value
		return ErrValidation{Fields: map[string]string{"body": "invalid"}}
	}
	return Validate(dst)
}

// Validate checks struct tags and maps the failures to field codes.
func Validate(v any) error {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return err
	}
	fields := make(map[string]string, len(ve))
	for _, fe := range ve {
		fields[fieldPath(fe)] = fieldCode(fe)
	}
	return ErrValidation{Fields: fields}
}

// fieldPath is the JSON path of the failing field without the struct name: "hackathon.teamName".
func fieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return fe.Field()
}

func fieldCode(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "required"
	case "max", "maxbytes":
		if fe.Kind() == reflect.String || fe.Tag() == "maxbytes" {
			return "too_long"
		}
		return "out_of_range"
	case "gte", "lte", "gt", "lt", "min":
		if fe.Kind() == reflect.String {
			return "invalid"
		}
		return "out_of_range"
	default:
		return "invalid"
	}
}

// RequireJSON rejects mutating requests that carry a body but are not application/json
// (multipart uploads excepted). With SameSite=Lax cookies this covers CSRF (architecture.md#auth).
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.ContentLength != 0 {
				mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if mt != "application/json" && mt != "multipart/form-data" {
					RespondError(w, r, ErrValidation{Fields: map[string]string{"body": "invalid"}})
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
