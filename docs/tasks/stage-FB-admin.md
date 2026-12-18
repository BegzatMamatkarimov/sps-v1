# Stage F-B — Dean administration (F1)
Goal: the dean manages users, structure and settings in the app; nothing needs a database edit.
Depends on: F-A. Lanes: B (FB-01…FB-05), F (FB-06…FB-09, against MSW mocks), join FB-10. Only lane B adds migrations (0006).
All endpoints are DEAN only under `/dean/*`; every route gets a row in `rbac_admin_test.go`.

### FB-01 Inactive users
Read: data-model.md#people, decisions.md (15)
Do: migration 0006: `users.is_active bool not null default true`. Login and `RequireAuth` answer 401 for inactive users. Seed unchanged.
Test: both paths; an inactive user's existing cookie stops working.

### FB-02 Users API
Read: api.md#dean, api.md#access
Do: `GET/POST /dean/users`, `PATCH /dean/users/{id}`, `POST /dean/users/{id}/password`. The role cannot change after creation. Student needs `groupId` and `studentNumber`. Password reset returns the new password once. The dean cannot deactivate their own account.
Test: CRUD, 409 on duplicate email, 422 on bad fields, RBAC rows.

### FB-03 Groups, subjects and semesters
Read: data-model.md#study
Do: POST/PATCH/DELETE for `/dean/groups`, `/dean/subjects`, `/dean/semesters` (including `current` switch: exactly one current semester, switched in one transaction). Delete answers 409 while children exist.
Test: the 409 cases, one current semester, RBAC.

### FB-04 Offerings CRUD
Read: data-model.md#study
Do: `/dean/offerings` POST/PATCH/DELETE. The teacher must have role TEACHER; unique (subject, group, semester) → 409; delete with grades or attendance → 409.
Test: the same cases, RBAC.

### FB-05 Settings API
Read: api.md#dean, architecture.md (domain calculations)
Do: move the parsers of `service/performance_config.go` into one validator used for both reading and writing. `GET /dean/settings` (all settings plus `gradeScale` and `achievementPoints`), `PUT /dean/settings/{key}`, `PUT /dean/grade-scale` (contiguous 0–100), `PUT /dean/achievement-points` (all cells; points already granted stay as they are). Weights must sum to 1.
Test: invalid values → 422; PUT of the defaults leaves the smoke golden values unchanged.

### FB-06 Admin nav and Users page
Read: screens.md#dean-users, design-system.md
Do: DEAN nav section "Administration"; Users page: filters role/q/status, table Name, Email, Role, Group, Status, kebab (Edit, Reset password, Deactivate/Activate with confirm); temp-password dialog (shown once, copy button). Namespace `dean`.
Test: form schema and payload, temp-password dialog.

### FB-07 Structure page: groups and subjects
Read: screens.md#dean-structure
Do: tabs Groups, Subjects (and Semesters with the current switch); forms; a 409 shows a toast that names the blocking children.
Test: forms and the delete-conflict toast.

### FB-08 Structure page: offerings
Read: screens.md#dean-structure
Do: Offerings tab with semester and group filters; create/edit form (subject, group, teacher, semester).
Test: form payload.

### FB-09 Settings page
Read: screens.md#dean-settings
Do: tabs Weights, Risk, Rating, Grade scale, Points; one Save per tab, inline errors from the API; no value is hardcoded in the browser.
Test: sum-to-1 hint, contiguous-scale check, payloads.

### FB-10 Join
Read: verification.md
Do: `e2e/walkthrough/fb.spec.ts`: the dean changes a weight, the teacher's total changes, the dean reverts it; `smoke_fb`; golden numbers unchanged after the revert.
