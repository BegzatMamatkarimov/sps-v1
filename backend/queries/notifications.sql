-- name: NotifList :many
select id, kind::text as kind, payload, read_at, created_at
from notifications
where user_id = $1 and (not sqlc.arg(unread_only)::boolean or read_at is null)
order by created_at desc, id desc
limit sqlc.arg(page_limit)::int offset sqlc.arg(page_offset)::int;

-- name: NotifCount :one
select count(*)::int from notifications
where user_id = $1 and (not sqlc.arg(unread_only)::boolean or read_at is null);

-- name: NotifUnreadCount :one
select count(*)::int from notifications where user_id = $1 and read_at is null;

-- name: NotifMarkRead :execrows
-- A notice already read keeps its first read time; a foreign id matches nothing.
update notifications set read_at = coalesce(read_at, now()) where id = $1 and user_id = $2;

-- name: NotifMarkAllRead :exec
update notifications set read_at = now() where user_id = $1 and read_at is null;

-- name: NotifInsert :exec
insert into notifications (user_id, kind, payload) values ($1, $2::notification_kind, $3);

-- name: NotifInsertForStudents :exec
-- One row per active student (a new event).
insert into notifications (user_id, kind, payload)
select u.id, $1::notification_kind, $2
from users u where u.role = 'STUDENT' and u.is_active;

-- name: RiskStateGet :one
select level, method from student_risk_state where student_id = $1;

-- name: RiskStateUpsert :exec
insert into student_risk_state (student_id, level, method)
values ($1, $2, $3)
on conflict (student_id) do update set level = excluded.level, method = excluded.method, updated_at = now();

-- name: RiskStateClaim :execrows
-- Moves the remembered level; the one request that changes it (one row) is the one that announces it.
update student_risk_state set level = $2, method = $3, updated_at = now()
where student_id = $1 and level <> $2;

-- name: NotifActiveStudentIDs :many
select id from users where role = 'STUDENT' and is_active;

-- name: RiskStateList :many
select student_id, level, method from student_risk_state where student_id = any($1::uuid[]);

-- name: RiskStateInsertMissing :exec
-- The first computation of a student: remembered, never announced.
insert into student_risk_state (student_id, level, method)
select s, l, m
from (select unnest($1::uuid[]) as s, unnest($2::text[]) as l, unnest($3::text[]) as m) as t
on conflict (student_id) do nothing;

-- name: RiskRecipients :many
-- A student with the advisor of their group (null when the group has none).
select u.id as student_id, u.full_name, g.advisor_id
from users u
left join student_profiles sp on sp.user_id = u.id
left join groups g on g.id = sp.group_id
where u.id = any($1::uuid[]) and u.role = 'STUDENT' and u.is_active;
