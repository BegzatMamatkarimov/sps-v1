package service

import (
	"context"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
	"sps/internal/xlsx"
)

// Import kinds of POST /dean/import/{kind}.
const (
	ImportStudents   = "students"
	ImportGrades     = "grades"
	ImportAttendance = "attendance"
)

// importColumns are the headers of every template, in order. A file may order them differently.
var importColumns = map[string][]string{
	ImportStudents:   {"email", "full_name", "group", "student_number"},
	ImportGrades:     {"student_number", "subject_code", "semester", "kind", "score"},
	ImportAttendance: {"student_number", "subject_code", "semester", "date", "status"},
}

// importExample is the row of the template that shows the format.
var importExample = map[string][]any{
	ImportStudents:   {"student@example.kz", "Aigerim Sadykova", "IS-23-1", "2023001"},
	ImportGrades:     {"2023001", "ALG", "2026 Autumn", "RK1", 85.5},
	ImportAttendance: {"2023001", "ALG", "2026 Autumn", "2026-09-07", "PRESENT"},
}

// MaxNewAccounts bounds the accounts one import creates: every one costs a bcrypt hash, and the request has
// to finish within the server's write timeout.
const MaxNewAccounts = 1000

// ImportError is one problem of a file: the row as Excel numbers it, the column (header) and a code.
type ImportError struct {
	Row    int    `json:"row"`
	Column string `json:"column,omitempty"`
	Code   string `json:"code"`
}

// ImportCredential is a one-time password of an account created by an import; it is shown once.
type ImportCredential struct {
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Password string `json:"password"`
}

// ImportResult is the answer of POST /dean/import/{kind}. Unchanged counts rows that already match the
// database (a re-import changes nothing).
type ImportResult struct {
	DryRun      bool               `json:"dryRun"`
	Rows        int                `json:"rows"`
	Created     int                `json:"created"`
	Updated     int                `json:"updated"`
	Unchanged   int                `json:"unchanged"`
	Errors      []ImportError      `json:"errors"`
	Credentials []ImportCredential `json:"credentials,omitempty"`
}

// ErrImportRejected marks a commit that had row errors: the handler answers 422 with the result.
var ErrImportRejected = errors.New("import has errors")

// Import loads Excel files into the database (DEAN only). A file is read and checked completely before
// anything is written; a commit is one transaction, so it is all or nothing.
type Import struct {
	pool *pgxpool.Pool
	q    *store.Queries
	busy chan struct{} // at most maxImportJobs imports run at once: parsing and hashing are heavy
}

const maxImportJobs = 2

func NewImport(pool *pgxpool.Pool, q *store.Queries) *Import {
	return &Import{pool: pool, q: q, busy: make(chan struct{}, maxImportJobs)}
}

// Template returns the empty workbook of a kind: the headers and one example row.
func (s *Import) Template(a auth.Actor, kind string) ([]byte, error) {
	if err := requireDean(a); err != nil {
		return nil, err
	}
	cols, ok := importColumns[kind]
	if !ok {
		return nil, httpx.ErrNotFound
	}
	return xlsx.Write(kind, cols, [][]any{importExample[kind]})
}

// Run checks the file and, unless dryRun, writes it. With errors a commit writes nothing and returns
// ErrImportRejected next to the result.
func (s *Import) Run(ctx context.Context, a auth.Actor, kind string, data []byte, dryRun bool) (ImportResult, error) {
	if err := requireDean(a); err != nil {
		return ImportResult{}, err
	}
	cols, ok := importColumns[kind]
	if !ok {
		return ImportResult{}, httpx.ErrNotFound
	}
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	default:
		return ImportResult{}, httpx.ErrRateLimited
	}
	tab, err := xlsx.Read(data, cols)
	switch {
	case errors.Is(err, xlsx.ErrNotXLSX):
		return ImportResult{}, httpx.ErrValidation{Fields: map[string]string{"file": "invalid"}}
	case errors.Is(err, xlsx.ErrTooManyRows):
		return ImportResult{}, httpx.ErrValidation{Fields: map[string]string{"file": "too_many_rows"}}
	case errors.Is(err, xlsx.ErrNoHeader):
		return ImportResult{DryRun: dryRun, Errors: missingColumns(tab, cols)}, s.reject(dryRun, missingColumns(tab, cols))
	case err != nil:
		return ImportResult{}, err
	}
	res := ImportResult{DryRun: dryRun, Rows: len(tab.Rows), Errors: []ImportError{}}
	res.Errors = append(res.Errors, missingColumns(tab, cols)...)
	if len(res.Errors) > 0 {
		return res, s.reject(dryRun, res.Errors)
	}

	var plan *importPlan
	switch kind {
	case ImportStudents:
		plan, err = s.planStudents(ctx, tab)
	case ImportGrades:
		plan, err = s.planGrades(ctx, tab)
	default:
		plan, err = s.planAttendance(ctx, tab)
	}
	if err != nil {
		return ImportResult{}, err
	}
	res.Created, res.Updated, res.Unchanged = plan.created, plan.updated, plan.unchanged
	res.Errors = append(res.Errors, plan.errs...)
	sortErrors(res.Errors)
	if len(res.Errors) > 0 {
		return res, s.reject(dryRun, res.Errors)
	}
	if dryRun {
		return res, nil
	}
	if plan.prepare != nil {
		if res.Credentials, err = plan.prepare(); err != nil {
			return ImportResult{}, err
		}
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return plan.apply(ctx, s.q.WithTx(tx), a) })
	if isConcurrentChange(err) {
		return ImportResult{}, httpx.ErrConflict // a concurrent change took an email or a number, or removed a row
	}
	if err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

// reject is the error of a commit that has problems; a dry run reports them in the result only.
func (s *Import) reject(dryRun bool, errs []ImportError) error {
	if dryRun || len(errs) == 0 {
		return nil
	}
	return ErrImportRejected
}

func missingColumns(tab xlsx.Table, cols []string) []ImportError {
	var out []ImportError
	for _, c := range cols {
		if !tab.Has(c) {
			out = append(out, ImportError{Row: 1, Column: c, Code: "missing_column"})
		}
	}
	return out
}

// importPlan is a checked file: the counts, the problems and the writes to make.
type importPlan struct {
	created, updated, unchanged int
	errs                        []ImportError
	// prepare runs after the checks and before the transaction (it hashes the passwords of new accounts).
	prepare func() ([]ImportCredential, error)
	apply   func(ctx context.Context, q *store.Queries, a auth.Actor) error
}

func (p *importPlan) fail(row int, column, code string) {
	p.errs = append(p.errs, ImportError{Row: row, Column: column, Code: code})
}

func sortErrors(e []ImportError) {
	// by row, keeping the order they were found within a row (the column order of the template)
	sort.SliceStable(e, func(i, j int) bool { return e[i].Row < e[j].Row })
}

// parseScore reads a score cell: a number 0…100 with a point or a comma, kept to two decimals.
func parseScore(s string) (float64, string) {
	if s == "" {
		return 0, "required"
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, "invalid"
	}
	if v < 0 || v > 100 {
		return 0, "out_of_range"
	}
	return math.Round(v*100) / 100, ""
}

func importKey(parts ...string) string { return strings.Join(parts, "\x00") }

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// isConcurrentChange recognises what another writer can cause during a commit: a taken unique value, a
// deleted referenced row, a deadlock or a serialization failure. The caller may simply retry.
func isConcurrentChange(err error) bool {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return false
	}
	switch pg.Code {
	case "23505", "23503", "40P01", "40001":
		return true
	}
	return false
}
