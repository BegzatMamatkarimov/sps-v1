-- Read models of the advisor and dean areas. Scope (own group) is part of every key.

-- name: GetAdvisorGroup :one
select g.id, g.name, g.course from groups g where g.advisor_id = $1 order by g.name limit 1;

-- name: ListGroupMembers :many
select sp.user_id as student_id, u.full_name, sp.student_number
from student_profiles sp
join users u on u.id = sp.user_id
where sp.group_id = $1
order by u.full_name, sp.user_id;

-- name: CountPendingInGroup :one
select count(*)::int
from achievements a
join student_profiles sp on sp.user_id = a.student_id
where sp.group_id = $1 and a.status = 'PENDING';

-- name: GetStudentGroup :one
select sp.group_id, g.advisor_id
from student_profiles sp
join groups g on g.id = sp.group_id
where sp.user_id = $1;
