# Stage 3 — Student performance
Goal: all formulas tested in isolation; student sees dashboard, grades, attendance, rating with correct numbers.

### S3-01 Domain: scores and scale
Read: architecture.md#domain-calculations, testing.md#edge-cases
Do: `domain.Weights`, `domain.Scale`; `Total(rk1, rk2, exam *float64, w) *int` (half-up); `Scale.Lookup(total) (letter, points)`; validation of a scale (no gaps or overlaps 0–100).
Test: edge cases for total and scale; golden totals and letters.

### S3-02 Domain: GPA
Read: architecture.md#domain-calculations, testing.md#golden
Do: `GPA(items []Completed{Credits, Points}) *float64`; `CreditsEarned(items, debtBelow)`; helpers to group by semester (trend).
Test: edge cases; golden GPA 2.68 (assert unrounded within 1e-9 of 40.15/15) and credits 12.

### S3-03 Domain: attendance
Read: architecture.md#domain-calculations
Do: `AttendanceRate(counts{Present, Late, Absent, Excused}) *float64`; sum of counts.
Test: edge cases; golden 30/38.

### S3-04 Domain: risk
Read: architecture.md#domain-calculations, testing.md#edge-cases
Do: `RiskParams` (from settings), `AssessRisk(gpa *float64, attendance *float64, debts []string, p) Risk{Level, Score, Reasons}`.
Test: every rule alone, boundaries, combined; golden → MEDIUM, score 3, two reasons.

### S3-05 Domain: rating
Read: architecture.md#domain-calculations
Do: `Rank(entries []{StudentID, Name, GPA, Points}, mode, params) []Ranked` with competition ranking and tie rules; `Score` exposed.
Test: ties, cap, mode reorder; golden score 2.98 after rounding.

### S3-06 Performance service and summary API
Read: api.md#student, api.md#shared-types, backend/CLAUDE.md
Do: sqlc queries (offerings with grades for a student; attendance counts per offering; group and course peers with grades; approved points per student; settings and scale loaders with typed structs); `service.Performance` assembling `StudentSnapshot` (rows, gpa, trend, attendance, risk) for one student and in bulk for a set of students (one query per table, no N+1); handlers `GET /student/summary`, `/student/grades`, `/student/gpa-trend`, `GET /semesters`.
Test: API tests on `SeedMinimal` (ok, empty student, semester filter); matrix rows.

### S3-07 Attendance and rating API
Read: api.md#student
Do: `GET /student/attendance`, `GET /student/rating` (modes and scopes, `me` row, validation of query params).
Test: API tests incl. invalid `mode` → 422; rating order differs between modes in a prepared dataset.

### S3-08 Student dashboard
Read: screens.md#student-dashboard, api.md#student
Do: `api/student.ts` hooks; dashboard page with risk banner, stat grid, GPA trend chart, current grades card. Events and achievements cards render as placeholders with EmptyState until S4 (leave a TODO with the task id S4-10).
Test: risk banner hidden for LOW and shown with reasons for MEDIUM; stat values formatted.

### S3-09 Grades page
Read: screens.md#student-grades
Do: page with semester select (state in the URL query), summary row, table.
Test: missing values show a dash; total below 50 gets the danger style; semester change refetches.

### S3-10 Attendance page
Read: screens.md#student-attendance
Do: page with overall card and per-subject table with mini progress bars.
Test: null rate shows a dash.

### S3-11 Rating page
Read: screens.md#student-rating
Do: page with the two segmented controls (URL query), "My position" card, table with "You" row, formula caption.
Test: toggling mode changes the query and the order; own row highlighted.
Done: stage demo with `student@demo.kz`: GPA 2.68, attendance 79%, risk MEDIUM, as in `testing.md#golden`.
