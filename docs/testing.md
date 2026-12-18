# Testing

Rule: a task is done only when `make check` passes and the task's `Test:` items exist.

## Layers
| Layer | Tool | What | Where |
|---|---|---|---|
| Domain unit | go test, table-driven | every formula and edge case | `backend/internal/domain/*_test.go` |
| API integration | httptest + real PostgreSQL | status codes, payload shape, ownership, validation | `backend/internal/handler/*_test.go` |
| RBAC matrix | one table test | every endpoint × 4 roles + anonymous → expected status | `backend/internal/handler/rbac_test.go` + `rbac_<feature>_test.go` |
| AI | fake provider, fake HTTP server | tool loop, fallback, scoping, limits | `backend/internal/ai/*_test.go` |
| SPA unit | Vitest + Testing Library + MSW | utils, guards, forms, branching components | next to the source as `*.test.ts(x)` |
| E2E smoke | Playwright (stage S7) | the demo scenario, run locally and in CI | `frontend/e2e/` |

## Backend rules
- Test names: `TestGPA_SkipsIncompleteOfferings` (unit), `TestStudentSummary_OK`, `TestAchievementPatch_ApprovedConflict` (API).
- `internal/testutil`: `NewApp(t)` (migrated test DB + router), `Truncate(t, tables...)`, `SeedMinimal(t)` (1 group, 2 students, 1 teacher, 1 advisor, 1 dean, 1 completed offering), `LoginAs(t, app, role) *http.Cookie`, `DoJSON(t, app, method, path, body, cookie)`.
- Tests never depend on the demo seed except `seed_test.go`, which asserts the golden values below.
- Each API test covers: happy path, validation error (422 with `fields`), foreign resource (404), wrong role (covered by the matrix).
- No sleeps, no network, no real LLM. Time is injected (`clock func() time.Time`) where logic depends on today.
- Coverage: `internal/domain` ≥ 90%; no target elsewhere.

## Frontend rules
- Query by role and label (`getByRole`, `getByLabelText`), not by test id or class.
- Must-have tests: `format.ts`; route guard (redirect by role, 401 → login); login form; achievement form (hackathon fields appear, validation, payload); review dialog (comment required on reject, points follow level); rating mode toggle; gradebook dirty state; RiskBadge and StatusBadge variants; i18n key parity (each namespace has identical key sets in ru, kk, en).
- No snapshot tests, no tests of shadcn internals, no pixel assertions.

## Edge cases
- Total: missing component → no total; rounding half-up (84.5 → 85); bounds 0 and 100.
- Scale lookup: every boundary (49/50, 94/95, 24/25).
- GPA: no completed offerings → null; different credits; FX counts with 0.5.
- Attendance: all excused → null; late counts as attended.
- Risk: each rule alone; thresholds exactly at the boundary (gpa 2.0 → no penalty; attendance 70 → warning tier, 80 → no penalty); two debts; null inputs skipped.
- Rating: ties share a rank; `points_cap` clamps; mode switch reorders; `isMe` set.
- Points: every (type, level); rejected and pending give 0.

## Golden
Demo student `student@demo.kz` is hand-written in the seed. `seed_test.go` and one domain test assert exactly this.
Previous semester (complete), weights 0.3/0.3/0.4:
| Subject | Credits | RK1 | RK2 | Exam | Total | Letter | Points |
|---|---|---|---|---|---|---|---|
| Algorithms and Data Structures | 5 | 90 | 85 | 82 | 85 | B+ | 3.33 |
| Databases | 3 | 70 | 76 | 60 | 68 | C | 2.00 |
| Web Development | 4 | 96 | 100 | 95 | 97 | A | 4.00 |
| Discrete Mathematics | 3 | 50 | 56 | 40 | 48 | FX | 0.50 |
- Cumulative GPA = 40.15 / 15 = **2.68**. Credits earned (total ≥ 50) = **12**.
- Current semester: 4 offerings with RK1 only (no totals). Attendance in the current semester: 28 present, 2 late, 8 absent, 2 excused → 30 / 38 = **79%**. Previous semester: all present.
- Risk: GPA ok (0) + attendance below 80 (1) + one debt (2) = **3 → MEDIUM**, reasons `ATTENDANCE_WARNING`, `DEBT:Discrete Mathematics`.
- Achievements: one APPROVED hackathon, level WINNER, **30 points**; one PENDING certificate (0 points).
- Rating score in mode `gpa_plus` = 2.6767 + 1.0 × 30 / 100 = **2.98**.

## Definition of done (every task)
1. Behavior matches the spec sections in `Read:`.
2. Tests from `Test:` written and green; `make check` green.
3. No hardcoded strings, colors, thresholds. New i18n keys present in all three locale files.
4. New endpoint → row in the RBAC matrix test and (if the contract changed) `api.md` updated.
5. One commit with the task id; `docs/progress.md` box ticked in the same commit.
