-- name: ListSettings :many
select key, value from settings;

-- name: ListGradeScale :many
select min_score, max_score, letter, points from grade_scale order by min_score;

-- name: ListSemesters :many
select id, name, start_date, end_date, is_current from semesters order by start_date desc;

-- name: UpsertSetting :exec
insert into settings (key, value) values ($1, $2::jsonb)
on conflict (key) do update set value = excluded.value;

-- name: DeleteGradeScale :exec
delete from grade_scale;

-- name: InsertGradeScaleRow :exec
insert into grade_scale (min_score, max_score, letter, points) values ($1, $2, $3, $4);

-- name: UpsertAchievementPoints :exec
insert into achievement_points (type, level, points) values ($1::achievement_type, $2::achievement_level, $3)
on conflict (type, level) do update set points = excluded.points;
