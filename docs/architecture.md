# Architecture

## Overview
```
Browser (React SPA) ──/api/v1──> Go API ──> PostgreSQL
                                   └──> LLM providers (OpenAI-compatible HTTPS)
```
- Dev: Vite on :5173 proxies `/api` and `/uploads` to the API on :8080, so the browser sees one origin.
- Prod-like (stage S7): `docker compose up` runs `db`, `api`, `web` (nginx serves the built SPA and proxies `/api`).
- Cloud sessions (Claude Code on the web): PostgreSQL is started by `scripts/cloud-setup.sh`; no Docker needed.

## Stack
| Layer | Choice |
|---|---|
| API | Go, chi router, pgx/v5 pool, sqlc, goose (embedded migrations), slog |
| Auth | bcrypt + JWT (HS256) in an httpOnly cookie |
| Validation | go-playground/validator |
| DB | PostgreSQL 16 |
| SPA | React, Vite, TypeScript strict, React Router, TanStack Query |
| UI | Tailwind CSS, shadcn/ui, lucide-react, Recharts, sonner |
| Forms | react-hook-form + zod |
| i18n | react-i18next (ru default, kk, en) |
| Tests | go test (+ real PostgreSQL), Vitest + Testing Library + MSW, Playwright smoke (S7) |
| CI | GitHub Actions: backend job, frontend job |
| Full version | `github.com/xuri/excelize/v2` (Excel import and export, stage F-D); `github.com/signintech/gopdf` (PDF with an embedded TTF; confirmed in FD-01: MIT, v0.39.1, Kazakh glyphs checked by a test) with Noto Sans under the SIL OFL (`backend/internal/report/fonts/`); Caddy 2 as the public reverse proxy (stage F-A) |

Use the current stable versions at bootstrap time; pin them in `go.mod` and `package-lock.json`.

## Request flow
`chi middleware (request id, recover, log, auth) → handler (decode + validate) → service (ownership + orchestration) → store (sqlc) / domain (pure math) → respond JSON`.

## Auth
- `POST /auth/login` verifies bcrypt hash, sets cookie `sps_session` (JWT: `sub`, `role`, `exp` 7 days; `HttpOnly`, `SameSite=Lax`, `Secure` when `APP_ENV=production`).
- `RequireAuth` parses the cookie and loads the actor. `RequireRole(roles...)` gates route groups. Services check ownership.
- Mutating requests must have `Content-Type: application/json` (except the multipart upload), which together with `SameSite=Lax` covers CSRF for this project.
- Login is rate limited in memory: 10 attempts per minute per IP.

## Domain calculations
All formulas live in `backend/internal/domain`; parameters come from DB tables, defaults in `data-model.md#defaults`.
- **Total score** of an offering = `w_rk1*RK1 + w_rk2*RK2 + w_exam*EXAM`, rounded half-up to an integer. Exists only when all three are present.
- **Letter and points**: lookup of the total in `grade_scale`.
- **GPA** = `Σ(points × credits) / Σ credits` over completed offerings. Semester GPA and cumulative GPA. Output rounded to 2 decimals.
- **Attendance rate** = `(PRESENT + LATE) / (all − EXCUSED)`; `null` when the denominator is 0.
- **Risk** (method RULES). Inputs: cumulative GPA (skipped when no completed offerings), attendance rate of the current semester (all-time when the current one has no records; skipped when null), debts over all completed offerings. Score = `[gpa < gpa_low ? 2 : 0] + [att < att_low ? 2 : att < att_warn ? 1 : 0] + 2 × debts`, where a debt is a completed offering with total < `debt_below`. Level: `0–1 LOW, 2–3 MEDIUM, ≥4 HIGH`. Returns level, score and a list of reason codes (`LOW_GPA`, `LOW_ATTENDANCE`, `ATTENDANCE_WARNING`, `DEBT:<subject>`).
- **Risk** (method ML, stage F-C): logistic regression trained offline by `api ml-train` on a synthetic cohort and embedded as `internal/ml/model.json`. `settings.risk_method` picks RULES (default) or ML; ML levels come from `settings.risk_ml` cut-offs. Evaluation and the honest limits (synthetic data) are in `docs/thesis-notes/ml.md`.
- **Achievement points**: set at approval from `achievement_points(type, level)`.
- **Rating**: mode `gpa` sorts by cumulative GPA; mode `gpa_plus` sorts by `gpa + bonus_max × min(points, points_cap) / points_cap`. Ties: higher GPA, then full name. Equal score and GPA share a rank (competition ranking: 1, 2, 2, 4). Scope: `group` or `course` (same faculty and course year). A student without a completed offering is ranked with GPA 0 (and still gets the points bonus in `gpa_plus`).

## AI
See `ai-assistant.md`. The API owns provider keys; the SPA never calls an LLM directly.

## Files
Uploads (certificates): `UPLOAD_DIR` on disk, row in `files`. Allowed: pdf, png, jpg; ≤ 5 MB. Served by `GET /uploads/{id}` with access check (owner, advisor of the owner's group, dean).

## Environment variables
```
APP_ENV=development|production
PORT=8080
DATABASE_URL=postgres://sps:sps@localhost:5432/sps?sslmode=disable
TEST_DATABASE_URL=postgres://sps:sps@localhost:5432/sps_test?sslmode=disable
JWT_SECRET=change-me
UPLOAD_DIR=./uploads
AI_PROVIDERS=gemini,groq,openrouter,mock      # priority order
GEMINI_API_KEY=   GEMINI_MODEL=
GROQ_API_KEY=     GROQ_MODEL=
OPENROUTER_API_KEY=  OPENROUTER_MODEL=
```
Full version (stage F-A):
```
TRUSTED_PROXIES=        # CIDR list; X-Forwarded-For is honoured only from these peers
ALLOW_DEMO_SEED=false   # demo seed in production needs true
DB_PASSWORD=            # prod compose: database password (hex only), required by make deploy
SPS_ADMIN_PASSWORD=     # only for `api create-dean` (12–72 bytes), or pipe it to stdin
SPS_DOMAIN=             # public host name for Caddy
VITE_DEMO_ACCOUNTS=true # build arg; false hides the demo chips on the login page
```
A provider without a key is skipped. `mock` always works, so the chat UI is usable without keys.

## Full-version extensions (after MVP)
Excel import, schedule, kk/en translations, model switch UI, event recommendations, ML risk model, report export, notifications, dean admin CRUD. See `tasks/backlog.md`.
