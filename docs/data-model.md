# Data model

PostgreSQL. PK `id uuid default gen_random_uuid()` unless noted. All tables have `created_at timestamptz default now()`. Names are snake_case. FKs `on delete restrict` unless noted.

## Enums
- `user_role`: STUDENT, TEACHER, ADVISOR, DEAN
- `grade_kind`: RK1, RK2, EXAM
- `attendance_status`: PRESENT, ABSENT, LATE, EXCUSED
- `achievement_type`: HACKATHON, OLYMPIAD, CERTIFICATE, PUBLICATION, SPORT
- `achievement_level`: PARTICIPANT, FINALIST, PRIZE, WINNER
- `achievement_status`: PENDING, APPROVED, REJECTED
- `event_type`: HACKATHON, OLYMPIAD, CONFERENCE, OTHER
- `chat_role`: user, assistant, tool
- `notification_kind`: ACHIEVEMENT_REVIEWED, RISK_CHANGED, EVENT_CREATED (stage F-E)

## Tables
### People
- **users**: email (unique, lowercased), password_hash, full_name, role user_role, locale text default 'ru' check in (ru,kk,en)
- **faculties**: name
- **groups**: name (unique), faculty_id → faculties, course int (1–4), advisor_id → users (role ADVISOR)
- **student_profiles**: user_id PK → users, group_id → groups, student_number (unique), enrollment_year int
- **teacher_profiles**: user_id PK → users, faculty_id → faculties, position text

### Study
- **semesters**: name, start_date, end_date, is_current bool (partial unique index: only one true)
- **subjects**: code (unique), name, credits int (1–10)
- **offerings**: subject_id, group_id, teacher_id → users, semester_id; unique (subject_id, group_id, semester_id)
- **grades**: student_id → users, offering_id, kind grade_kind, score numeric(5,2) check 0–100, updated_by → users, updated_at; unique (student_id, offering_id, kind)
- **attendance**: student_id, offering_id, date, status attendance_status; unique (student_id, offering_id, date)

### Achievements
- **files**: owner_id → users, original_name, mime, size_bytes, storage_path
- **events**: type event_type, title, description, organizer, start_date, end_date, registration_deadline date null, url text null, tags text[], is_online bool, city text null, created_by → users
- **achievements**: student_id → users, type achievement_type, title, date, level achievement_level, description text null, file_id → files null, event_id → events null (on delete set null), status achievement_status default PENDING, points int default 0, reviewed_by → users null, reviewed_at null, review_comment text null
- **hackathon_details**: achievement_id PK → achievements (on delete cascade), team_name, team_members text[], project_name, project_description text null, github_url text null, demo_url text null

### Configuration
Edited by the dean through `/dean/settings` (stage F-B); seeded from `seed/reference.go` and by migration with `on conflict do nothing`.
- **grade_scale**: min_score int, max_score int, letter text, points numeric(3,2); PK (min_score)
- **achievement_points**: type achievement_type, level achievement_level, points int; PK (type, level)
- **settings**: key text PK, value jsonb

### Full version (stages F-B…F-E)
- **users**: `is_active bool not null default true` (migration 0006)
- **subjects**: `tags text[] not null default '{}'` (migration 0007)
- **settings** new keys (migration 0007): `risk_method` `"RULES"`, `risk_ml` `{"medium":0.35,"high":0.65}`, `recommend` `{"strong_min":80,"limit":5}`
- **schedule_slots**: offering_id → offerings, weekday int 1..6, starts_at time, ends_at time (> starts_at), room text null (migration 0008)
- **notifications**: user_id → users (cascade), kind notification_kind, payload jsonb, read_at null, created_at; index (user_id, created_at desc) (migration 0009)
- **student_risk_state**: student_id PK → users, level, method, updated_at (migration 0009)

### AI
- **chat_sessions**: user_id → users (on delete cascade), title
- **chat_messages**: session_id → chat_sessions (on delete cascade), role chat_role, content text, provider text null, model text null

## Indexes
grades (offering_id), grades (student_id); attendance (offering_id, date), attendance (student_id); achievements (student_id), achievements (status); student_profiles (group_id); chat_messages (session_id, created_at); events (start_date).
Foreign-key indexes added in migration 0005: offerings (teacher_id), offerings (group_id, semester_id), offerings (semester_id), groups (advisor_id), groups (faculty_id), teacher_profiles (faculty_id), chat_sessions (user_id, created_at desc), achievements (event_id), files (owner_id).

## Defaults
`grade_scale`:
| score | letter | points |
|---|---|---|
| 95–100 | A | 4.00 |
| 90–94 | A- | 3.67 |
| 85–89 | B+ | 3.33 |
| 80–84 | B | 3.00 |
| 75–79 | B- | 2.67 |
| 70–74 | C+ | 2.33 |
| 65–69 | C | 2.00 |
| 60–64 | C- | 1.67 |
| 55–59 | D+ | 1.33 |
| 50–54 | D | 1.00 |
| 25–49 | FX | 0.50 |
| 0–24 | F | 0.00 |

`achievement_points` (same for every type): PARTICIPANT 5, FINALIST 10, PRIZE 20, WINNER 30.

`settings`:
```
score_weights   {"rk1":0.3,"rk2":0.3,"exam":0.4}
risk            {"gpa_low":2.0,"att_low":70,"att_warn":80,"debt_below":50}
rating          {"bonus_max":1.0,"points_cap":100}
```

## Seed
Deterministic: `rand.New(rand.NewSource(42))`.
- 1 faculty; 3 groups: `IS-23-1` (course 2), `IS-23-2` (course 2), `CS-22-1` (course 3); 20 students each.
- 6 teachers, 3 advisors (one per group), 1 dean.
- 2 semesters: previous (all grades complete) and current (`is_current`; RK1 for all, RK2 for about half of offerings, no EXAM).
- 8 subjects; 4 offerings per group per semester.
- Attendance: 2 sessions per week per offering; previous semester full, current up to the middle.
- About 12% of students land in MEDIUM/HIGH risk.
- 40 achievements (mixed types, levels, statuses; about 60% APPROVED), 10 events (6 upcoming, 4 past; 5 hackathons).
- Demo accounts, password `demo1234`: `student@demo.kz` (golden student, group IS-23-1), `teacher@demo.kz` (teaches in IS-23-1), `advisor@demo.kz` (advisor of IS-23-1), `dean@demo.kz`.
- The golden student's data is hand-written, not random: see `testing.md#golden`.
