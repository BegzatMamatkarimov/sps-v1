package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// MaxUploadBytes is the size limit of a certificate (docs/architecture.md#files).
const MaxUploadBytes = 5 << 20

// allowed content types, decided by sniffing the bytes, never by the name the client sent
var allowedTypes = map[string]string{
	"application/pdf": ".pdf",
	"image/png":       ".png",
	"image/jpeg":      ".jpg",
}

// MaxFilesPerStudent caps the files of one student: uploads that no achievement references are never
// deleted, so the number must be bounded.
const MaxFilesPerStudent = 200

// Files stores uploaded certificates in UPLOAD_DIR and serves them with an access check.
type Files struct {
	q   *store.Queries
	dir string
}

func NewFiles(q *store.Queries, dir string) *Files { return &Files{q: q, dir: dir} }

// cleanName keeps the base name of what the client sent: no directories, no control characters.
func cleanName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if name == "." || name == "/" || name == "" {
		name = "file"
	}
	if len(name) > 200 {
		name = name[:200]
	}
	return name
}

// Upload validates, stores and registers a file of the calling student. data is read up to the limit + 1
// byte by the caller so that an oversized file is detected without buffering it whole.
func (s *Files) Upload(ctx context.Context, a auth.Actor, originalName string, data []byte) (FileDTO, error) {
	if a.Role != auth.RoleStudent {
		return FileDTO{}, httpx.ErrForbidden
	}
	if len(data) > MaxUploadBytes {
		return FileDTO{}, httpx.ErrValidation{Fields: map[string]string{"file": "too_long"}}
	}
	if len(data) == 0 {
		return FileDTO{}, httpx.ErrValidation{Fields: map[string]string{"file": "required"}}
	}
	if n, err := s.q.CountFilesByOwner(ctx, a.UserID); err != nil {
		return FileDTO{}, err
	} else if n >= MaxFilesPerStudent {
		return FileDTO{}, httpx.ErrRateLimited // the quota is used up
	}
	mime := http.DetectContentType(data[:min(len(data), 512)])
	ext, ok := allowedTypes[mime]
	if !ok {
		return FileDTO{}, httpx.ErrValidation{Fields: map[string]string{"file": "invalid"}}
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return FileDTO{}, err
	}
	stored := hex.EncodeToString(raw[:]) + ext // a random name: the client's name never reaches the disk
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return FileDTO{}, err
	}
	if err := os.WriteFile(filepath.Join(s.dir, stored), data, 0o600); err != nil {
		return FileDTO{}, err
	}
	name := cleanName(originalName)
	id, err := s.q.InsertFile(ctx, store.InsertFileParams{
		OwnerID: a.UserID, OriginalName: name, Mime: mime, SizeBytes: int64(len(data)), StoragePath: stored,
	})
	if err != nil {
		_ = os.Remove(filepath.Join(s.dir, stored))
		return FileDTO{}, err
	}
	return FileDTO{ID: id, Name: name, URL: FileURL(id)}, nil
}

// StoredFile is an opened file ready to be streamed.
type StoredFile struct {
	Name string
	Mime string
	Data *os.File
}

var storedName = regexp.MustCompile(`^[0-9a-f]{32}\.(pdf|png|jpg)$`)

// Open returns the file if the actor may see it: the owner, the advisor of the owner's group, the dean.
// Anything else (including an unknown id) is a 404.
func (s *Files) Open(ctx context.Context, a auth.Actor, id string) (StoredFile, error) {
	if !httpx.IsUUID(id) {
		return StoredFile{}, httpx.ErrNotFound
	}
	f, err := s.q.GetFileForAccess(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredFile{}, httpx.ErrNotFound
	}
	if err != nil {
		return StoredFile{}, err
	}
	switch a.Role {
	case auth.RoleStudent:
		if f.OwnerID != a.UserID {
			return StoredFile{}, httpx.ErrNotFound
		}
	case auth.RoleAdvisor:
		if f.AdvisorID == nil || *f.AdvisorID != a.UserID {
			return StoredFile{}, httpx.ErrNotFound
		}
	case auth.RoleDean:
	default:
		return StoredFile{}, httpx.ErrForbidden
	}
	if !storedName.MatchString(f.StoragePath) { // never follow a path that is not one of ours
		return StoredFile{}, httpx.ErrNotFound
	}
	fh, err := os.Open(filepath.Join(s.dir, f.StoragePath))
	if errors.Is(err, os.ErrNotExist) {
		return StoredFile{}, httpx.ErrNotFound
	}
	if err != nil {
		return StoredFile{}, err
	}
	return StoredFile{Name: f.OriginalName, Mime: f.Mime, Data: fh}, nil
}

// ReadLimited reads at most MaxUploadBytes+1 bytes, so an oversized upload is noticed but not buffered.
func ReadLimited(r io.Reader) ([]byte, error) {
	var buf bytes.Buffer
	_, err := io.Copy(&buf, io.LimitReader(r, MaxUploadBytes+1))
	return buf.Bytes(), err
}
