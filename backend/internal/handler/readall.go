package handler

import (
	"io"

	"sps/internal/httpx"
)

// readAll reads at most max bytes; a longer body is a validation error, not a truncated file.
func readAll(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, httpx.ErrValidation{Fields: map[string]string{"file": "too_long"}}
	}
	return b, nil
}
