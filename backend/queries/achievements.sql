-- name: ListAchievementPoints :many
select type::text as type, level::text as level, points from achievement_points;

-- name: InsertAchievement :one
insert into achievements (student_id, type, title, date, level, description, file_id, event_id)
values (sqlc.arg(student_id), sqlc.arg(type)::achievement_type, sqlc.arg(title), sqlc.arg(date),
        sqlc.arg(level)::achievement_level, sqlc.narg(description), sqlc.narg(file_id), sqlc.narg(event_id))
returning id;

-- Resets the review when a rejected achievement is edited (it goes back to PENDING).
-- name: UpdateAchievement :execrows
update achievements
set type = sqlc.arg(type)::achievement_type, title = sqlc.arg(title), date = sqlc.arg(date),
    level = sqlc.arg(level)::achievement_level, description = sqlc.narg(description),
    file_id = sqlc.narg(file_id), event_id = sqlc.narg(event_id),
    status = 'PENDING', points = 0, reviewed_by = null, reviewed_at = null, review_comment = null
where id = sqlc.arg(id) and status <> 'APPROVED'; -- an approval that lands first wins: nothing to edit any more

-- name: DeleteAchievement :execrows
delete from achievements where id = $1 and status <> 'APPROVED';

-- name: UpsertHackathonDetails :exec
insert into hackathon_details (achievement_id, team_name, team_members, project_name, project_description, github_url, demo_url)
values ($1, $2, $3, $4, $5, $6, $7)
on conflict (achievement_id) do update
set team_name = excluded.team_name, team_members = excluded.team_members, project_name = excluded.project_name,
    project_description = excluded.project_description, github_url = excluded.github_url, demo_url = excluded.demo_url;

-- name: DeleteHackathonDetails :exec
delete from hackathon_details where achievement_id = $1;

-- One achievement with everything the API shows, plus what access checks need (owner, owner's group
-- and that group's advisor).
-- name: GetAchievement :one
select a.id, a.student_id, su.full_name as student_name, a.type::text as type, a.title, a.date, a.level::text as level,
       a.description, a.file_id, f.original_name as file_name, a.event_id, a.status::text as status, a.points,
       a.review_comment, a.reviewed_at, ru.full_name as reviewer_name, a.created_at,
       sp.group_id, g.advisor_id,
       h.team_name, h.team_members, h.project_name, h.project_description, h.github_url, h.demo_url
from achievements a
join users su on su.id = a.student_id
left join student_profiles sp on sp.user_id = a.student_id
left join groups g on g.id = sp.group_id
left join users ru on ru.id = a.reviewed_by
left join files f on f.id = a.file_id
left join hackathon_details h on h.achievement_id = a.id
where a.id = $1;

-- A student's own list, newest first; both filters are optional.
-- name: ListStudentAchievements :many
select a.id, a.student_id, su.full_name as student_name, a.type::text as type, a.title, a.date, a.level::text as level,
       a.description, a.file_id, f.original_name as file_name, a.event_id, a.status::text as status, a.points,
       a.review_comment, a.reviewed_at, ru.full_name as reviewer_name, a.created_at,
       h.team_name, h.team_members, h.project_name, h.project_description, h.github_url, h.demo_url
from achievements a
join users su on su.id = a.student_id
left join users ru on ru.id = a.reviewed_by
left join files f on f.id = a.file_id
left join hackathon_details h on h.achievement_id = a.id
where a.student_id = $1
  and (sqlc.narg('status')::text is null or a.status::text = sqlc.narg('status'))
  and (sqlc.narg('type')::text is null or a.type::text = sqlc.narg('type'))
order by a.date desc, a.created_at desc;

-- name: GetFileOwner :one
select owner_id from files where id = $1;

-- name: EventExists :one
select exists(select 1 from events where id = $1);

-- name: InsertFile :one
insert into files (owner_id, original_name, mime, size_bytes, storage_path)
values ($1, $2, $3, $4, $5)
returning id;

-- A file with what the access check needs: its owner and the advisor of the owner's group.
-- name: GetFileForAccess :one
select f.id, f.owner_id, f.original_name, f.mime, f.size_bytes, f.storage_path, g.advisor_id
from files f
left join student_profiles sp on sp.user_id = f.owner_id
left join groups g on g.id = sp.group_id
where f.id = $1;

-- The advisor's inbox: achievements of the students of the advisor's groups. Pending ones oldest first
-- (the longest-waiting on top), reviewed ones by review date, newest first.
-- name: ListGroupAchievements :many
select a.id, a.student_id, su.full_name as student_name, a.type::text as type, a.title, a.date, a.level::text as level,
       a.description, a.file_id, f.original_name as file_name, a.event_id, a.status::text as status, a.points,
       a.review_comment, a.reviewed_at, ru.full_name as reviewer_name, a.created_at,
       h.team_name, h.team_members, h.project_name, h.project_description, h.github_url, h.demo_url
from achievements a
join users su on su.id = a.student_id
join student_profiles sp on sp.user_id = a.student_id
join groups g on g.id = sp.group_id
left join users ru on ru.id = a.reviewed_by
left join files f on f.id = a.file_id
left join hackathon_details h on h.achievement_id = a.id
where g.advisor_id = sqlc.arg(advisor_id) and a.status::text = sqlc.arg(status)
order by case when a.status = 'PENDING' then a.created_at end asc nulls last,
         a.reviewed_at desc nulls last, a.created_at desc;

-- Applies a decision only while the achievement is still PENDING and still has the type and level the advisor
-- looked at: two advisors (two clicks), or a student editing at the same moment, cannot slip a different
-- achievement through (the points were computed for the type and level that were read).
-- name: ReviewAchievement :execrows
update achievements
set status = sqlc.arg(status)::achievement_status, level = sqlc.arg(level)::achievement_level, points = sqlc.arg(points),
    reviewed_by = sqlc.arg(reviewed_by), reviewed_at = now(), review_comment = sqlc.narg(review_comment)
where id = sqlc.arg(id) and status = 'PENDING'
  and type = sqlc.arg(expected_type)::achievement_type and level = sqlc.arg(expected_level)::achievement_level;

-- name: CountFilesByOwner :one
select count(*)::int from files where owner_id = $1;
