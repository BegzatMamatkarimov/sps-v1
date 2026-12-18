# Stage 4 — Achievements and events
Goal: the core of the order. Student submits achievements (hackathons with project details), advisor reviews, points change the rating, dean runs the events catalog.

### S4-01 Achievements API (student)
Read: api.md#achievements, api.md#shared-types, data-model.md#achievements
Do: sqlc queries; `domain.PointsFor(table, type, level)`; service with rules (hackathon block required for HACKATHON and forbidden otherwise; date not in the future; edit and delete only while PENDING or REJECTED; edit of REJECTED → PENDING and clears review fields); handlers list, create, get, patch, delete.
Test: create each type; hackathon without details → 422; patch APPROVED → 409; another student's id → 404; matrix rows.

### S4-02 Uploads
Read: architecture.md#files, api.md#achievements
Do: `POST /uploads` (multipart, sniff content type, size limit, random storage name), `GET /uploads/{id}` with access check; `file_id` ownership checked when attached to an achievement.
Test: pdf ok; exe renamed to .pdf rejected; >5 MB rejected; advisor of another group gets 404.

### S4-03 Achievements list page
Read: screens.md#student-achievements
Do: `api/achievements.ts`; list page with status tabs and counts, type filter, summary, cards, kebab actions with delete confirmation.
Test: tabs filter; delete confirm flow; rejected card shows the comment.

### S4-04 Achievement form
Read: screens.md#achievement-form
Do: create and edit form: zod schema with conditional hackathon block, tag input for team members, date picker, dropzone with progress, event select, prefill from `?eventId=`.
Test: hackathon fields appear only for the type; validation (required, GitHub URL, future date); payload shape; prefill from an event.

### S4-05 Achievement detail
Read: screens.md#achievement-detail
Do: detail page with the four cards and conditional actions.
Test: actions hidden when APPROVED; review card only after review.

### S4-06 Review API (advisor)
Read: api.md#achievements, architecture.md#domain-calculations
Do: `GET /advisor/reviews`, `POST /achievements/{id}/review` (own group only; level correction; points from the table at approval; comment required on reject; 409 when not PENDING); transaction.
Test: approve sets points, reviewer, time; reject without comment → 422; other group's achievement → 404; second review → 409; matrix rows.

### S4-07 Reviews page (advisor)
Read: screens.md#reviews
Do: `api/advisor.ts`; page with tabs and table; review dialog with level select, live points line, comment, three footer buttons; sidebar badge with the pending count.
Test: reject requires a comment; points line follows the level; after approve the row disappears from Pending.

### S4-08 Events API
Read: api.md#events, data-model.md#achievements
Do: sqlc queries; handlers list (filters `type`, `when`, `q`), get, create, patch, delete (dean); date validation.
Test: `when=upcoming` uses the injected clock; end before start → 422; student POST → 403; matrix rows.

### S4-09 Events management (dean)
Read: screens.md#dean-events
Do: `api/events.ts`; table page with tabs and search; event dialog (create and edit) with all validations; delete with confirm.
Test: online switch hides city; deadline after start date rejected; save sends the right payload.

### S4-10 Events catalog (student) and dashboard cards
Read: screens.md#student-events, screens.md#student-dashboard
Do: catalog page with filters and cards; "I took part" → form prefilled; replace the two dashboard placeholders from S3-08 with real "Upcoming events" and "Recent achievements" cards.
Test: deadline within 7 days gets the warning style; "I took part" navigates with `eventId`.

### S4-11 End-to-end rule check
Read: testing.md#layers
Do: one API integration test: student B is below student A by GPA; B submits a hackathon WINNER; advisor approves; `/student/rating?mode=gpa_plus` now ranks B above A while `mode=gpa` is unchanged; summary points updated.
Done: stage demo: student adds a hackathon with project and GitHub link → advisor approves → rating place changes.
