# Stage F-E — Engagement: schedule (F4), notifications (F9)
Goal: students and teachers see a weekly schedule; users get in-app notices.
Depends on: F-C (the risk method affects risk-change notices). Lanes: B (FE-01…FE-04), F (FE-05…FE-07), join FE-08. Migrations 0008 (schedule) and 0009 (notifications), both in lane B.
Scope decisions: notifications are in-app only (no email); schedule slots have no type and no odd/even weeks.

### FE-01 Schedule slots and dean API
Read: data-model.md#study
Do: migration 0008 `schedule_slots` (offering, weekday 1–6, starts_at, ends_at > starts_at, room nullable); `GET /dean/schedule?groupId|teacherId`, POST/PATCH/DELETE `/dean/schedule/{id}`; 409 on overlaps of the same group, teacher or room.
Test: the three overlap cases, RBAC rows.

### FE-02 My schedule
Read: api.md#access
Do: `GET /schedule/me?weekStart`: a student gets their group's slots, a teacher their own offerings; advisor and dean get 403.
Test: scoping, RBAC.

### FE-03 Notifications API
Read: data-model.md (notifications)
Do: migration 0009: enum `notification_kind` (ACHIEVEMENT_REVIEWED, RISK_CHANGED, EVENT_CREATED), `notifications` (user_id cascade, kind, payload jsonb, read_at nullable, index (user_id, created_at desc)), `student_risk_state` (student_id, level, method, updated_at). Endpoints: `GET /notifications?unread&page`, `GET /notifications/unread-count`, `POST /notifications/{id}/read`, `POST /notifications/read-all`. A foreign notification answers 404. Text is built from i18n keys plus the payload, never stored.
Test: ownership, read and read-all.

### FE-04 Notification hooks
Read: FE-03
Do: create notices on: achievement review result (to the student), new event (one row per student), risk level change (to the student and the group's advisor; triggers are teacher grade/attendance writes and settings changes, compared with `student_risk_state`). The first computation of a student creates no notice.
Test: one test per trigger; the first computation is silent.

### FE-05 Dean schedule editor
Read: screens.md#dean-schedule
Do: week grid editor for a group or a teacher with the overlap error shown inline.
Test: form payload.

### FE-06 Schedule page
Read: screens.md#schedule
Do: `/schedule` week view (a list below 768 px) for STUDENT and TEACHER, today highlighted, empty state.
Test: week rendering, empty state.

### FE-07 Bell and notifications page
Read: screens.md#topbar
Do: topbar bell with an unread badge (polling every 60 s), popover with the last 10 and "Mark all read", `/notifications` page with paging.
Test: badge count, mark read.

### FE-08 Join
Read: verification.md
Do: `e2e/walkthrough/fe.spec.ts` (advisor approves an achievement → the student's bell shows it; a teacher's grade change moves a risk level → notice); `smoke_fe`.
