-- Bulk loads for the performance service: one query per table for any number of students.

-- One row per (student, offering of the student's group, grade component). A group offering without
-- grades yields one row with an empty kind and no score, so the subject still appears.
-- name: ListGradeRows :many
select sp.user_id as student_id, o.id as offering_id, o.semester_id,
       sub.code as subject_code, sub.name as subject_name, sub.credits,
       t.full_name as teacher_name,
       coalesce(g.kind::text, '')::text as kind, g.score
from student_profiles sp
join offerings o on o.group_id = sp.group_id
join subjects sub on sub.id = o.subject_id
join users t on t.id = o.teacher_id
left join grades g on g.student_id = sp.user_id and g.offering_id = o.id
where sp.user_id = any($1::uuid[]);

-- Only offerings of the student's own group are counted (the ones ListGradeRows returns).
-- name: ListAttendanceCounts :many
select a.student_id, a.offering_id, a.status::text as status, count(*)::int as n
from attendance a
join offerings o on o.id = a.offering_id
join student_profiles sp on sp.user_id = a.student_id and sp.group_id = o.group_id
where a.student_id = any($1::uuid[])
group by a.student_id, a.offering_id, a.status;

-- name: ListAchievementTotals :many
select student_id,
       count(*) filter (where status = 'APPROVED')::int as approved,
       count(*) filter (where status = 'PENDING')::int as pending,
       coalesce(sum(points) filter (where status = 'APPROVED'), 0)::int as points
from achievements
where student_id = any($1::uuid[])
group by student_id;

-- Students of one group.
-- name: ListGroupStudents :many
select sp.user_id, u.full_name, g.name as group_name
from student_profiles sp
join users u on u.id = sp.user_id
join groups g on g.id = sp.group_id
where sp.group_id = $1
order by u.full_name, sp.user_id;

-- Students of all groups of the same faculty and course year as the given group.
-- name: ListCourseStudents :many
select sp.user_id, u.full_name, g.name as group_name
from groups base
join groups g on g.faculty_id = base.faculty_id and g.course = base.course
join student_profiles sp on sp.group_id = g.id
join users u on u.id = sp.user_id
where base.id = $1
order by u.full_name, sp.user_id;

-- Dated attendance of one semester, for the risk model (features are cut at a date).
-- name: ListAttendanceDates :many
select a.student_id, a.date, a.status::text as status
from attendance a
join offerings o on o.id = a.offering_id
join student_profiles sp on sp.user_id = a.student_id and sp.group_id = o.group_id
where a.student_id = any($1::uuid[]) and o.semester_id = $2
order by a.student_id, a.date;
