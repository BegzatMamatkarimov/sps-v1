-- name: AdminListUsers :many
select u.id, u.email, u.full_name, u.role, u.is_active,
       g.id as group_id, g.name as group_name, sp.student_number,
       count(*) over ()::int as total
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where (sqlc.narg(role)::user_role is null or u.role = sqlc.narg(role)::user_role)
  and (sqlc.narg(is_active)::boolean is null or u.is_active = sqlc.narg(is_active)::boolean)
  and (sqlc.narg(q)::text is null
       or u.full_name ilike '%' || sqlc.narg(q)::text || '%' escape '\'
       or u.email ilike '%' || sqlc.narg(q)::text || '%' escape '\')
order by u.full_name, u.id
limit sqlc.arg(page_limit) offset sqlc.arg(page_offset);

-- name: AdminGetUser :one
select u.id, u.email, u.full_name, u.role, u.is_active,
       g.id as group_id, g.name as group_name, sp.student_number
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where u.id = $1;

-- name: AdminInsertUser :one
insert into users (email, password_hash, full_name, role)
values (lower($1), $2, $3, $4)
returning id;

-- name: AdminInsertStudentProfile :exec
insert into student_profiles (user_id, group_id, student_number, enrollment_year)
values ($1, $2, $3, $4);

-- name: AdminUpdateUser :execrows
update users set email = lower($2), full_name = $3, is_active = $4 where id = $1;

-- name: AdminUpdateStudentProfile :execrows
update student_profiles set group_id = $2, student_number = $3 where user_id = $1;

-- name: AdminGroupCourse :one
select course from groups where id = $1;

-- name: AdminCountUsers :one
select count(*)::int
from users u
where (sqlc.narg(role)::user_role is null or u.role = sqlc.narg(role)::user_role)
  and (sqlc.narg(is_active)::boolean is null or u.is_active = sqlc.narg(is_active)::boolean)
  and (sqlc.narg(q)::text is null
       or u.full_name ilike '%' || sqlc.narg(q)::text || '%' escape '\'
       or u.email ilike '%' || sqlc.narg(q)::text || '%' escape '\');
