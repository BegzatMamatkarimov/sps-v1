-- name: StructFirstFaculty :one
select id from faculties order by created_at, id limit 1;

-- name: StructGetGroup :one
select g.id, g.name, g.course, g.advisor_id, coalesce(a.full_name, '')::text as advisor_name,
       (select count(*) from student_profiles sp where sp.group_id = g.id)::int as students
from groups g
left join users a on a.id = g.advisor_id
where g.id = $1;

-- name: StructInsertGroup :one
insert into groups (name, faculty_id, course, advisor_id) values ($1, $2, $3, $4) returning id;

-- name: StructUpdateGroup :execrows
update groups set name = $2, course = $3, advisor_id = $4 where id = $1;

-- name: StructDeleteGroup :execrows
delete from groups where id = $1;

-- name: StructGroupChildren :one
select (select count(*) from student_profiles sp where sp.group_id = $1::uuid)::int as students,
       (select count(*) from offerings o where o.group_id = $1::uuid)::int as offerings;

-- name: StructUserRole :one
select role from users where id = $1 and is_active;

-- name: StructListSubjects :many
select s.id, s.code, s.name, s.credits,
       (select count(*) from offerings o where o.subject_id = s.id)::int as offerings
from subjects s
order by s.code;

-- name: StructGetSubject :one
select s.id, s.code, s.name, s.credits,
       (select count(*) from offerings o where o.subject_id = s.id)::int as offerings
from subjects s where s.id = $1;

-- name: StructInsertSubject :one
insert into subjects (code, name, credits) values ($1, $2, $3) returning id;

-- name: StructUpdateSubject :execrows
update subjects set code = $2, name = $3, credits = $4 where id = $1;

-- name: StructDeleteSubject :execrows
delete from subjects where id = $1;

-- name: StructGetSemester :one
select s.id, s.name, s.start_date, s.end_date, s.is_current,
       (select count(*) from offerings o where o.semester_id = s.id)::int as offerings
from semesters s where s.id = $1;

-- name: StructInsertSemester :one
insert into semesters (name, start_date, end_date) values ($1, $2, $3) returning id;

-- name: StructUpdateSemester :execrows
update semesters set name = $2, start_date = $3, end_date = $4 where id = $1;

-- name: StructClearCurrentSemester :exec
update semesters set is_current = false where is_current and id <> $1::uuid;

-- name: StructSetCurrentSemester :exec
update semesters set is_current = true where id = $1;

-- name: StructDeleteSemester :execrows
delete from semesters where id = $1;

-- name: StructListOfferings :many
select o.id, o.subject_id, s.code as subject_code, s.name as subject_name,
       o.group_id, g.name as group_name, o.teacher_id, t.full_name as teacher_name,
       o.semester_id, sem.name as semester_name,
       (select count(*) from grades gr where gr.offering_id = o.id)::int as grades,
       (select count(*) from attendance at where at.offering_id = o.id)::int as attendance
from offerings o
join subjects s on s.id = o.subject_id
join groups g on g.id = o.group_id
join users t on t.id = o.teacher_id
join semesters sem on sem.id = o.semester_id
where (sqlc.narg(semester_id)::uuid is null or o.semester_id = sqlc.narg(semester_id)::uuid)
  and (sqlc.narg(group_id)::uuid is null or o.group_id = sqlc.narg(group_id)::uuid)
  and (sqlc.narg(id)::uuid is null or o.id = sqlc.narg(id)::uuid)
order by sem.start_date desc, g.name, s.code;

-- name: StructInsertOffering :one
insert into offerings (subject_id, group_id, teacher_id, semester_id) values ($1, $2, $3, $4) returning id;

-- name: StructUpdateOffering :execrows
update offerings set subject_id = $2, group_id = $3, teacher_id = $4, semester_id = $5 where id = $1;

-- name: StructDeleteOffering :execrows
delete from offerings where id = $1;

-- name: StructRefExists :one
select (select count(*) from subjects sb where sb.id = sqlc.arg(subject_id)::uuid)::int as subjects,
       (select count(*) from groups gp where gp.id = sqlc.arg(group_id)::uuid)::int as groups,
       (select count(*) from semesters sm where sm.id = sqlc.arg(semester_id)::uuid)::int as semesters,
       coalesce((select us.role::text from users us where us.id = sqlc.arg(teacher_id)::uuid and us.is_active), '')::text as teacher_role;
