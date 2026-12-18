-- name: GetUserByEmail :one
select u.id, u.email, u.password_hash, u.full_name, u.role, u.locale,
       g.id as group_id, g.name as group_name, sp.student_number
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where u.email = lower($1) and u.is_active;

-- name: GetUserByID :one
select u.id, u.email, u.full_name, u.role, u.locale,
       g.id as group_id, g.name as group_name, sp.student_number
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where u.id = $1 and u.is_active;

-- name: GetUserCard :one
-- Like GetUserByID but also for deactivated accounts: their history stays visible to staff.
select u.id, u.email, u.full_name, u.role, u.locale,
       g.id as group_id, g.name as group_name, sp.student_number
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where u.id = $1;

-- name: GetPasswordHash :one
select password_hash from users where id = $1;

-- name: UpdateUserLocale :execrows
update users set locale = $2 where id = $1;

-- name: UpdateUserPassword :execrows
update users set password_hash = $2 where id = $1;

-- name: GetUserRole :one
select role from users where id = $1 and is_active;
