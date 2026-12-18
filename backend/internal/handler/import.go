package handler

import (
	"errors"
	"mime"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
	"sps/internal/xlsx"
)

type importHandler struct {
	svc *service.Import
}

const xlsxMime = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// RegisterImport mounts the Excel import (DEAN only): templates and POST /dean/import/{kind}.
func RegisterImport(r chi.Router, d Deps) {
	h := &importHandler{svc: service.NewImport(d.DB, d.Queries())}
	d.ForRoles(r, func(r chi.Router) {
		r.Use(httpx.NoStore)
		// one pair of routes per kind, so every path is listed literally in the access matrix
		for _, kind := range []string{service.ImportStudents, service.ImportGrades, service.ImportAttendance} {
			r.Get("/dean/import/"+kind+"/template", h.template(kind))
			r.Post("/dean/import/"+kind, h.run(kind))
		}
	}, auth.RoleDean)
}

func (h *importHandler) template(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := h.svc.Template(actor(r), kind)
		if err != nil {
			httpx.RespondError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", xlsxMime)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": kind + "-template.xlsx"}))
		_, _ = w.Write(b)
	}
}

// run is POST /dean/import/{kind}?dryRun=true|false: multipart with one `file`. A dry run reports what a
// commit would do; a commit with row errors answers 422 with the same body and writes nothing.
func (h *importHandler) run(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { h.runKind(w, r, kind) }
}

func (h *importHandler) runKind(w http.ResponseWriter, r *http.Request, kind string) {
	dryRun, err := parseDryRun(r.URL.Query().Get("dryRun"))
	if err != nil {
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"dryRun": "invalid"}})
		return
	}
	// the whole request is capped a little above the file limit (multipart framing)
	r.Body = http.MaxBytesReader(w, r.Body, xlsx.MaxBytes+(1<<20))
	file, header, err := r.FormFile("file")
	if err != nil {
		code := "required"
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			code = "too_long"
		} else if !errors.Is(err, http.ErrMissingFile) {
			code = "invalid"
		}
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"file": code}})
		return
	}
	defer func() { _ = file.Close() }()
	if header.Size > xlsx.MaxBytes {
		httpx.RespondError(w, r, httpx.ErrValidation{Fields: map[string]string{"file": "too_long"}})
		return
	}
	data, err := readAll(file, xlsx.MaxBytes)
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	res, err := h.svc.Run(r.Context(), actor(r), kind, data, dryRun)
	if errors.Is(err, service.ErrImportRejected) {
		httpx.Respond(w, http.StatusUnprocessableEntity, res)
		return
	}
	if err != nil {
		httpx.RespondError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, res)
}

// parseDryRun reads the dryRun flag: only true or false are accepted (an empty value is a commit), so a
// typo can never write data the caller meant to only check.
func parseDryRun(v string) (bool, error) {
	if v == "" {
		return false, nil
	}
	return strconv.ParseBool(v)
}
