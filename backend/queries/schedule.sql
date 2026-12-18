-- name: ScheduleList :many
-- Slots of the current semester (or of the given one), optionally of one group or one teacher.
select s.id, s.offering_id, s.weekday::int as weekday,
       to_char(s.starts_at, 'HH24:MI') as starts_at, to_char(s.ends_at, 'HH24:MI') as ends_at, s.room,
       sub.id as subject_id, sub.code as subject_code, sub.name as subject_name,
       o.group_id, g.name as group_name, o.teacher_id, t.full_name as teacher_name
from schedule_slots s
join offerings o on o.id = s.offering_id
join subjects sub on sub.id = o.subject_id
join groups g on g.id = o.group_id
join users t on t.id = o.teacher_id
join semesters sem on sem.id = o.semester_id
where (sqlc.narg(id)::uuid is null or s.id = sqlc.narg(id)::uuid)
  and (sqlc.narg(group_id)::uuid is null or o.group_id = sqlc.narg(group_id)::uuid)
  and (sqlc.narg(teacher_id)::uuid is null or o.teacher_id = sqlc.narg(teacher_id)::uuid)
  and (sqlc.narg(id)::uuid is not null
       or (sqlc.narg(semester_id)::uuid is null and sem.is_current)
       or sem.id = sqlc.narg(semester_id)::uuid)
order by s.weekday, s.starts_at, g.name, s.id;

-- name: ScheduleCountByOffering :one
select count(*)::int from schedule_slots where offering_id = $1;

-- name: ScheduleOffering :one
select group_id, teacher_id, semester_id from offerings where id = $1;

-- name: ScheduleOverlaps :one
-- How many other slots of the same semester collide with the given time: in the same group, with the same
-- teacher, or in the same room (compared without case and surrounding spaces).
select
    count(*) filter (where o.group_id = me.group_id)::int as same_group,
    count(*) filter (where o.teacher_id = me.teacher_id)::int as same_teacher,
    count(*) filter (where nullif(lower(btrim(sqlc.arg(room)::text)), '') is not null
                       and lower(btrim(s.room)) = lower(btrim(sqlc.arg(room)::text)))::int as same_room
from schedule_slots s
join offerings o on o.id = s.offering_id
join offerings me on me.id = sqlc.arg(offering_id)::uuid
where o.semester_id = me.semester_id
  and s.weekday = sqlc.arg(weekday)::int
  and s.starts_at < sqlc.arg(ends_at)::time
  and sqlc.arg(starts_at)::time < s.ends_at
  and s.id <> sqlc.arg(self_id)::uuid;

-- name: ScheduleInsert :one
insert into schedule_slots (offering_id, weekday, starts_at, ends_at, room)
values ($1, $2, $3::time, $4::time, nullif(btrim($5::text), ''))
returning id;

-- name: ScheduleUpdate :execrows
update schedule_slots
set offering_id = $2, weekday = $3, starts_at = $4::time, ends_at = $5::time, room = nullif(btrim($6::text), '')
where id = $1;

-- name: ScheduleDelete :execrows
delete from schedule_slots where id = $1;

-- name: ScheduleLock :exec
-- Serialises schedule writes: the overlap check and the write must not interleave with another writer.
select pg_advisory_xact_lock(7203801);
