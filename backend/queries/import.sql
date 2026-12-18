-- name: ImportGroups :many
select id, name, course from groups;

-- name: ImportSubjects :many
select id, code from subjects;

-- name: ImportSemesters :many
select id, name from semesters;

-- name: ImportUsers :many
-- Every account with its student profile (if any): emails and student numbers must be unique across them.
select u.id, u.email, u.full_name, u.role, u.is_active, sp.group_id, sp.student_number
from users u
left join student_profiles sp on sp.user_id = u.id;

-- name: ImportOfferings :many
select id, subject_id, group_id, semester_id from offerings;

-- name: ImportGradesFor :many
select student_id, offering_id, kind::text as kind, score::float8 as score
from grades
where student_id = any($1::uuid[]) and offering_id = any($2::uuid[]);

-- name: ImportAttendanceFor :many
select student_id, offering_id, date, status::text as status
from attendance
where student_id = any($1::uuid[]) and offering_id = any($2::uuid[]);

-- name: ImportRenameUser :exec
-- The import only changes the name of an existing student; the e-mail is its key and is_active is left
-- alone, so a concurrent deactivation is never undone.
update users set full_name = $2 where id = $1 and full_name is distinct from $2;

-- name: ImportUpsertGrades :exec
-- Only rows whose score really changes are written, so a re-import leaves updated_at alone.
insert into grades (student_id, offering_id, kind, score, updated_by)
select s, o, k::grade_kind, v::numeric(5, 2), $5::uuid
from (select unnest($1::uuid[]) as s, unnest($2::uuid[]) as o, unnest($3::text[]) as k, unnest($4::float8[]) as v) as t
on conflict (student_id, offering_id, kind) do update
    set score = excluded.score, updated_by = excluded.updated_by, updated_at = now()
    where grades.score is distinct from excluded.score;

-- name: ImportUpsertAttendance :exec
insert into attendance (student_id, offering_id, date, status)
select s, o, d, st::attendance_status
from (select unnest($1::uuid[]) as s, unnest($2::uuid[]) as o, unnest($3::date[]) as d, unnest($4::text[]) as st) as t
on conflict (student_id, offering_id, date) do update
    set status = excluded.status
    where attendance.status is distinct from excluded.status;
