# Backend rules (Go)

Stack: Go, chi, pgx/v5, sqlc, goose (embedded), golang-jwt, bcrypt, go-playground/validator, slog. Module name: `sps`.

## Structure
```
cmd/api/        main: serve | migrate | seed
internal/config     env parsing
internal/httpx      router, middleware, JSON respond, error mapping
internal/handler    one file per feature with `RegisterX(r chi.Router, deps)`; `routes.go` only calls them, one line each
internal/auth       password, jwt, RequireAuth, RequireRole
internal/domain     PURE logic: scores, gpa, attendance, risk, rating, points. No DB, no HTTP.
internal/store      sqlc output (generated, committed). Never edit by hand.
internal/service    use-cases: load via store, call domain, enforce ownership
internal/handler    HTTP: decode, validate, call service, respond
internal/ai         provider, tools, assistant loop
internal/seed       deterministic demo data
migrations/         goose *.sql (never edit an applied migration; add a new one)
queries/            sqlc *.sql
```
Dependency direction: handler → service → store/domain. domain imports nothing internal.

## Conventions
- Handlers are thin. Business rules live in `domain` (pure) or `service`.
- Every service method takes `auth.Actor{UserID, Role}` and checks ownership itself. Role check alone is not enough.
- Errors: return typed errors (`httpx.ErrNotFound`, `ErrForbidden`, `ErrValidation{Fields}`); one mapper turns them into the JSON error format from `docs/api.md#conventions`.
- A student requesting another student's resource gets 404, not 403.
- SQL only in `queries/<feature>.sql`. Run `make gen` after changing them. Never hand-merge generated files: after a merge, rerun `make gen` and commit the result. Money-style precision: scores are `numeric(5,2)`, GPA computed in Go with float64 and rounded only at output.
- Context first argument everywhere. No global state except the logger.
- Config only via env (`.env.example` lists everything).
- Time: store UTC `timestamptz`; dates as `date`.

## Tests
- `domain`: table-driven unit tests, no DB. Target ≥90% coverage.
- `handler`: `httptest` against a real PostgreSQL (`TEST_DATABASE_URL`), helpers in `internal/testutil` (`NewApp(t)`, `LoginAs(t, role)`). Each test truncates the tables it touches.
- Every new endpoint adds rows to the RBAC matrix in its feature file `internal/handler/rbac_<feature>_test.go` (`func init() { rbacRows = append(rbacRows, ...) }`); `rbac_test.go` only runs the matrix.
- AI: only fake providers in tests. No network in tests.
- Run: `cd backend && go test ./...`
