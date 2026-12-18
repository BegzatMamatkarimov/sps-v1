# Stage 1 — Data and auth
Goal: full schema, deterministic demo data, login with roles, guarded routes in the SPA.

### S1-01 Migration: people
Read: data-model.md#enums, data-model.md#people
Do: migration `0002_people.sql`: enum `user_role`; tables users, faculties, groups, student_profiles, teacher_profiles with constraints and indexes; down migration.
Test: migration applies and rolls back on the test DB.

### S1-02 Migration: study
Read: data-model.md#enums, data-model.md#study, data-model.md#configuration
Do: `0003_study.sql`: enums grade_kind, attendance_status; tables semesters, subjects, offerings, grades, attendance, grade_scale, achievement_points (needs achievement enums → create them here), settings; indexes.
Test: applies and rolls back; the "one current semester" partial unique index rejects a second current row.

### S1-03 Migration: achievements and AI
Read: data-model.md#achievements, data-model.md#ai, data-model.md#indexes
Do: `0004_achievements_ai.sql`: enums achievement_status, event_type, chat_role; tables files, events, achievements, hackathon_details, chat_sessions, chat_messages; indexes.
Test: applies and rolls back; deleting an achievement cascades to hackathon_details.

### S1-04 Password and JWT
Read: architecture.md#auth
Do: `internal/auth`: `HashPassword`, `CheckPassword` (bcrypt cost 10; cost 4 under `go test`), `IssueToken(userID, role, ttl)`, `ParseToken` (HS256, rejects other algorithms and expired tokens), `Actor{UserID, Role}`.
Test: round trip; wrong password; expired token; tampered token; `alg:none` rejected.

### S1-05 Auth endpoints
Read: api.md#conventions, api.md#auth, architecture.md#auth
Do: sqlc queries for users (by email, by id, update locale, update password) with the student's group joined; handlers `POST /auth/login`, `POST /auth/logout`, `GET /me`, `PATCH /me`, `POST /me/password`; cookie settings; in-memory login rate limiter; request validation helper (`httpx.Decode` → 422 with `fields`).
Test: login ok sets cookie; wrong password 401 (same response for unknown email); `/me` without cookie 401; locale validation; password change requires the current password; 11th login attempt within a minute → 429.

### S1-06 Auth middleware and RBAC harness
Read: api.md#access, backend/CLAUDE.md
Do: `RequireAuth` (cookie → actor in context), `RequireRole(...)`; route groups per role prepared in the router; `testutil.SeedMinimal`, `LoginAs`, `DoJSON`; `rbac_test.go` with the matrix runner and `rbac_auth_test.go` with the rows for existing endpoints; `handler/routes.go` with one `RegisterX` call per feature.
Test: matrix passes for `/me`, `/auth/logout`, `/health`.

### S1-07 Seed: reference data and users
Read: data-model.md#defaults, data-model.md#seed
Do: `internal/seed` + `api seed` (truncates everything, then inserts in one transaction): settings, grade_scale, achievement_points, faculty, 3 groups, dean, 3 advisors, 6 teachers, 60 students with realistic Kazakh and Russian full names, the 4 demo accounts. Makefile `seed`.
Test: `seed_test.go`: counts per role; demo accounts can log in; running the seed twice gives identical row counts.

### S1-08 Seed: study data
Read: data-model.md#seed, testing.md#golden
Do: semesters, 8 subjects, offerings (golden student's group gets exactly the four golden subjects in the previous semester; `teacher@demo.kz` teaches at least two offerings of IS-23-1), grades and attendance generated from a per-student "ability" value so that about 12% end up at risk; golden student's rows hand-written.
Test: golden student's raw rows equal `testing.md#golden` (scores and attendance counts).

### S1-09 Seed: achievements and events
Read: data-model.md#seed, testing.md#golden
Do: 10 events with believable titles, organizers, tags; 40 achievements with hackathon_details for hackathons, points set for APPROVED ones from the table, reviewer = the group's advisor; golden student's two achievements; at least 3 PENDING in IS-23-1 for the advisor demo.
Test: golden achievements; every APPROVED row has points equal to the table value; every HACKATHON has details.

### S1-10 SPA auth flow
Read: frontend/CLAUDE.md, screens.md#shell, api.md#shared-types
Do: `api/common.ts` (User and enums), `api/auth.ts` (`useMe`, `useLogin`, `useLogout`), router with a public `/login` (unstyled form for now) and protected area; `RequireRole` guard; `/` → role home; placeholder pages for the four role homes; 401 from any request → `/login`.
Test: guard redirects anonymous to `/login`, wrong role to 403 page, `/` to the role home; login form submits and navigates.
Done: the four demo accounts land on their own placeholder home.
