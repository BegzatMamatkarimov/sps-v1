-- Teacher read models (docs/api.md#teacher). Ownership is the where clause: only offerings of the teacher.

-- name: ListTeacherOfferings :many
select o.id, o.semester_id, sub.code as subject_code, sub.name as subject_name, sub.credits,
       g.id as group_id, g.name as group_name
from offerings o
join subjects sub on sub.id = o.subject_id
join groups g on g.id = o.group_id
where o.teacher_id = sqlc.arg(teacher_id)::uuid
  and (sqlc.narg(semester_id)::uuid is null or o.semester_id = sqlc.narg(semester_id)::uuid)
order by sub.name, g.name, o.id;

-- name: ListStudentsOfGroups :many
select sp.group_id, sp.user_id as student_id, u.full_name
from student_profiles sp
join users u on u.id = sp.user_id
where sp.group_id = any(sqlc.arg(group_ids)::uuid[])
order by u.full_name, sp.user_id;

-- One own offering (the teacher id is part of the key: another teacher's offering is "not found").
-- name: GetTeacherOffering :one
select o.id, o.semester_id, sub.code as subject_code, sub.name as subject_name, sub.credits,
       g.id as group_id, g.name as group_name,
       sem.name as semester_name, sem.start_date as semester_start, sem.end_date as semester_end
from offerings o
join subjects sub on sub.id = o.subject_id
join groups g on g.id = o.group_id
join semesters sem on sem.id = o.semester_id
where o.id = sqlc.arg(id)::uuid and o.teacher_id = sqlc.arg(teacher_id)::uuid;

-- Writes are scoped in SQL as well as in the service: only the teacher of the offering can write to it.
-- name: UpsertGrade :exec
insert into grades (student_id, offering_id, kind, score, updated_by)
select sqlc.arg(student_id), o.id, sqlc.arg(kind)::grade_kind, sqlc.arg(score), sqlc.arg(teacher_id)::uuid
from offerings o
where o.id = sqlc.arg(offering_id)::uuid and o.teacher_id = sqlc.arg(teacher_id)::uuid
on conflict (student_id, offering_id, kind)
do update set score = excluded.score, updated_by = excluded.updated_by, updated_at = now();

-- name: DeleteGrade :exec
delete from grades g
using offerings o
where g.offering_id = o.id and o.id = sqlc.arg(offering_id)::uuid and o.teacher_id = sqlc.arg(teacher_id)::uuid
  and g.student_id = sqlc.arg(student_id) and g.kind = sqlc.arg(kind)::grade_kind;

-- name: ListOfferingAttendanceOn :many
select student_id, status::text as status from attendance where offering_id = $1 and date = $2;

-- name: UpsertAttendance :exec
insert into attendance (student_id, offering_id, date, status)
select sqlc.arg(student_id), o.id, sqlc.arg(date), sqlc.arg(status)::attendance_status
from offerings o
where o.id = sqlc.arg(offering_id)::uuid and o.teacher_id = sqlc.arg(teacher_id)::uuid
on conflict (student_id, offering_id, date) do update set status = excluded.status;
