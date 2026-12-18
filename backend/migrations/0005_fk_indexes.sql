-- +goose Up
-- Indexes for foreign keys used by access checks ("my offerings", "my groups") and by ON DELETE checks.
create index offerings_teacher_id_idx on offerings (teacher_id);
create index offerings_group_semester_idx on offerings (group_id, semester_id);
create index offerings_semester_id_idx on offerings (semester_id);
create index groups_advisor_id_idx on groups (advisor_id);
create index groups_faculty_id_idx on groups (faculty_id);
create index teacher_profiles_faculty_id_idx on teacher_profiles (faculty_id);
create index chat_sessions_user_created_idx on chat_sessions (user_id, created_at desc);
create index achievements_event_id_idx on achievements (event_id);
create index files_owner_id_idx on files (owner_id);

-- +goose Down
drop index files_owner_id_idx;
drop index achievements_event_id_idx;
drop index chat_sessions_user_created_idx;
drop index teacher_profiles_faculty_id_idx;
drop index groups_faculty_id_idx;
drop index groups_advisor_id_idx;
drop index offerings_semester_id_idx;
drop index offerings_group_semester_idx;
drop index offerings_teacher_id_idx;
