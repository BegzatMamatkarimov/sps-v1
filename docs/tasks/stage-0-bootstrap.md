# Stage 0 — Bootstrap
Goal: empty but working monorepo; API answers `/health`, SPA shows it, tests and CI run.

### S0-01 Repo skeleton
Read: CLAUDE.md
Do:
- Root files: `.gitignore` (Go, Node, `.env`, `uploads/`, `dist/`, IDE folders), `.editorconfig`, `.env.example` (all variables from `architecture.md#environment-variables`), `README.md` (name, one paragraph, "see docs/").
- `Makefile` with the targets listed in CLAUDE.md as stubs that print "not implemented" (filled by later tasks).
Done: `make` lists targets; no code yet.

### S0-02 Backend skeleton
Read: backend/CLAUDE.md, architecture.md#stack
Do:
- `backend/go.mod` (module `sps`), `cmd/api/main.go` with subcommands `serve` (default), `migrate`, `seed` (the last two print "todo").
- `internal/config` (env → struct, fails fast on missing `DATABASE_URL`, `JWT_SECRET`), `internal/httpx` (chi router, request id, recover, slog access log, JSON `Respond`, `RespondError` with the format from `api.md#conventions`).
- `GET /api/v1/health` → `{status:"ok"}` (db field added in S0-03). Graceful shutdown on SIGINT/SIGTERM.
- Makefile: `dev-api`, backend part of `test` and `lint` (`go vet ./...`).
Test: health handler returns 200 and JSON; error mapper maps each typed error to its status and code.
Done: `make dev-api` serves `/api/v1/health`.

### S0-03 Database and migrations
Read: backend/CLAUDE.md, architecture.md#environment-variables
Do:
- pgx pool in `internal/store/db.go`; goose with embedded `migrations/*.sql`; `api migrate` applies them.
- First migration `0001_init.sql`: `create extension if not exists pgcrypto`.
- `/health` pings the DB and returns `db:"ok"` or 503 with `db:"down"`.
- `internal/testutil.NewApp(t)`: connects to `TEST_DATABASE_URL`, runs migrations once per package, skips the test with a clear message when the variable is empty.
- Makefile: `migrate`, `db-up` (docker compose, see S0-06).
Test: health with DB up; `NewApp` smoke test.
Done: `make migrate` works in the cloud session database.

### S0-04 sqlc
Read: backend/CLAUDE.md
Do: `sqlc.yaml` (engine postgresql, pgx/v5, output `internal/store`, emit JSON tags off, `emit_pointers_for_null_types: true`); one sample query file `queries/health.sql` (`select 1`) to prove generation; Makefile `gen` via `go run github.com/sqlc-dev/sqlc/cmd/sqlc@<pinned version> generate`.
Done: `make gen` produces compiling code; generated files committed.

### S0-05 Frontend skeleton
Read: frontend/CLAUDE.md, architecture.md#stack
Do:
- Vite React TS app in `frontend/`; strict TS; alias `@` → `src`; ESLint + Prettier; Tailwind installed (no theme yet).
- Vitest + Testing Library + MSW configured (`src/test/setup.ts`, handlers in `src/mocks/handlers/`).
- Vite dev proxy: `/api` and `/uploads` → `http://localhost:8080`.
- `api/client.ts`: `request<T>(method, path, body?)` with `credentials:"include"`, error parsing into `ApiError {status, code, fields}`.
- Temporary home page that calls `/api/v1/health` and shows the status.
- Makefile: `dev-web`, `setup`, frontend parts of `test` and `lint` (`eslint`, `tsc --noEmit`).
Test: `client.ts` parses a success and an error response (MSW).
Done: `make dev-web` shows "API: ok" with the API running.

### S0-06 Local and cloud tooling
Read: architecture.md#overview
Do:
- `docker-compose.yml` with service `db` only (postgres:16, user/password/db `sps`, healthcheck, named volume) plus an init script that also creates `sps_test`.
- Verify `scripts/cloud-setup.sh` in this session: PostgreSQL reachable through `DATABASE_URL`, both databases exist; fix the script if not.
- Makefile `check` = `lint` + `test`. README: "Run locally" section (5 commands).
Done: `make check` green in the cloud session.

### S0-07 CI
Read: testing.md#layers
Do: `.github/workflows/ci.yml` on push and PR: job `backend` (postgres service, `go vet`, `go test ./...` with `TEST_DATABASE_URL`), job `frontend` (`npm ci`, lint, typecheck, test, build). Cache Go and npm.
Done: workflow file valid (`actionlint` if available, otherwise careful review); the PR for this stage shows green checks.

### S0-08 Verification tooling
Read: verification.md, testing.md#layers
Do:
- Makefile: `build-web` (vite build), `stack-up` (migrate, seed, start API and `vite preview` on :4173 in the background with PID files and logs in `.run/`, wait for `/api/v1/health` up to 30 s), `stack-down`, `smoke`, `shots STAGE=`.
- `vite preview` proxies `/api` and `/uploads` to :8080 like the dev server.
- `scripts/smoke.sh`: bash + curl + jq helpers (`login <role>` keeps a cookie jar per role, `expect_status`, `expect_json <jq-path> <value>`), prints `PASS/FAIL` lines and a summary, exits non-zero on any FAIL; stage functions run in order (`smoke_s0` checks `/health` now).
- Playwright in `frontend/e2e/`: config (baseURL :4173, projects desktop 1280×800 and mobile 390×844, `executablePath` from `PLAYWRIGHT_CHROMIUM_PATH` when set), helper `shot(page, name)` saving to `docs/reports/screenshots/<STAGE>/`, a fixture that fails the test on console errors and failed requests, `walkthrough/s0.spec.ts` (opens the home page, checks "API: ok", one screenshot).
- Browser install: try `npx playwright install --with-deps chromium`; if the download is blocked, try the OS package (`apt-get install -y chromium` or `chromium-browser`) and set `PLAYWRIGHT_CHROMIUM_PATH`; if both fail, record the blocked domain in `docs/decisions.md` and keep `make shots` printing a clear skip message.
- `.run/` and `frontend/test-results/` in `.gitignore`.
Done: `make stack-up && make smoke && make shots STAGE=S0 && make stack-down` works in the cloud session (or shots is skipped with a recorded reason).
