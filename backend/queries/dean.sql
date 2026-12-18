-- Read models of the dean area (the whole faculty: no ownership scope beyond the role).

-- name: ListStudentsForDean :many
select sp.user_id as student_id, u.full_name, sp.student_number, g.id as group_id, g.name as group_name
from student_profiles sp
join users u on u.id = sp.user_id
join groups g on g.id = sp.group_id
where (sqlc.narg(group_id)::uuid is null or g.id = sqlc.narg(group_id)::uuid)
  and (sqlc.narg(q)::text is null
       or strpos(lower(u.full_name), lower(sqlc.narg(q))) > 0
       or strpos(lower(sp.student_number), lower(sqlc.narg(q))) > 0)
order by u.full_name, sp.user_id;

-- name: ListGroupsOverview :many
select g.id, g.name, g.course, g.advisor_id, coalesce(a.full_name, '')::text as advisor_name,
       (select count(*) from student_profiles sp where sp.group_id = g.id)::int as students
from groups g
left join users a on a.id = g.advisor_id
order by g.course, g.name;

-- name: CountApprovedByType :many
select type::text as type, count(*)::int as n from achievements where status = 'APPROVED' group by type;
