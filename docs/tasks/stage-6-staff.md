# Stage 6 — Teacher, advisor, dean
Goal: every role has a meaningful workspace.

### S6-01 Teacher API: offerings and grades
Read: api.md#teacher, api.md#shared-types
Do: handlers `GET /teacher/offerings`, `GET /teacher/offerings/{id}`, `PUT …/grades` (upsert and delete in one transaction; integers 0–100; students must belong to the offering's group), `GET /teacher/at-risk`.
Test: save then read back totals and letters; score 101 → 422; student from another group → 422; other teacher's offering → 404; matrix rows.

### S6-02 Teacher API: attendance
Read: api.md#teacher
Do: `GET` and `PUT …/attendance` by date (future date → 422; date outside the semester → 422).
Test: upsert twice keeps one row per student and date; validations.

### S6-03 Teacher dashboard
Read: screens.md#teacher-dashboard
Do: `api/teacher.ts`; page with semester select, stat grid, subject cards, at-risk table.
Test: cards link to the offering page; empty state without offerings.

### S6-04 Gradebook tab
Read: screens.md#offering
Do: offering page with tabs; gradebook with inline inputs, keyboard navigation, dirty tracking, sticky save bar, discard, leave confirmation, optimistic totals replaced by the server response.
Test: editing marks dirty and counts changes; invalid value blocks save; save sends only changed cells; discard restores.

### S6-05 Attendance and students tabs
Read: screens.md#offering
Do: attendance tab (date picker, mark all present, segmented status per student, save, counters); students tab (read-only table).
Test: "Mark all present" fills every row; future dates disabled.

### S6-06 Advisor and staff-profile API
Read: api.md#advisor, api.md#staff
Do: `GET /advisor/overview`, `GET /advisor/students` (filters), `GET /students/{id}` for advisor (own group) and dean; reuse `service.Performance` bulk snapshot.
Test: overview numbers on a prepared group; other group's student → 404; teacher → 403 (matrix rows).

### S6-07 Advisor dashboard and students
Read: screens.md#advisor-dashboard, screens.md#advisor-students, screens.md#advisor-rating
Do: dashboard (stat grid, risk bar, needs-attention, waiting-for-review), students table with filters and sorting, rating page reusing the rating table component.
Test: risk filter narrows the table; pending card links to reviews.

### S6-08 Student page for staff
Read: screens.md#student-page
Do: shared page for `/advisor/students/:id` and `/dean/students/:id` reusing grades table, trend chart, attendance table, achievements list (read-only dialog).
Test: renders for both roles' routes; back link returns to the right list.

### S6-09 Dean API
Read: api.md#dean
Do: `GET /dean/analytics` (bulk snapshot of all students; aggregates per group; grade distribution of the selected semester; achievements by type; top 5 in `gpa_plus`), `GET /dean/students` (filters, paging), `GET /dean/groups`.
Test: aggregates on a prepared dataset; paging and filters; matrix rows.

### S6-10 Dean analytics page
Read: screens.md#dean-analytics, design-system.md#charts
Do: `api/dean.ts`; page with stat grid, groups table with mini risk bars, two bar charts, top students.
Test: group row navigates to the filtered students list.

### S6-11 Dean students page
Read: screens.md#dean-students
Do: table with search (debounced 300 ms), group and risk selects, pagination, all state in the URL.
Test: filters update the URL and the request params.

### S6-12 RBAC matrix completion
Read: api.md#access, api.md#endpoints
Do: tests only. Compare the router's registered routes with the matrix: the test fails when a route has no matrix row. Fill any gaps.
Done: stage demo: teacher enters grades → student's numbers change; advisor and dean see the same student consistently.
