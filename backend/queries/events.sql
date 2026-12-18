-- Filters are optional; `when` is "upcoming" (not finished yet), "past" or "all". Upcoming events start
-- soonest first, the others newest first.
-- name: ListEvents :many
select e.id, e.type::text as type, e.title, e.description, e.organizer, e.start_date, e.end_date,
       e.registration_deadline, e.url, e.tags, e.is_online, e.city
from events e
where (sqlc.narg('type')::text is null or e.type::text = sqlc.narg('type'))
  and (sqlc.arg('when')::text = 'all'
       or (sqlc.arg('when')::text = 'upcoming' and e.end_date >= sqlc.arg('today')::date)
       or (sqlc.arg('when')::text = 'past' and e.end_date < sqlc.arg('today')::date))
  and (sqlc.narg('q')::text is null
       or strpos(lower(e.title || ' ' || e.organizer || ' ' || array_to_string(e.tags, ' ')), lower(sqlc.narg('q'))) > 0)
order by case when sqlc.arg('when')::text = 'upcoming' then e.start_date end asc, e.start_date desc, e.title;

-- name: GetEvent :one
select e.id, e.type::text as type, e.title, e.description, e.organizer, e.start_date, e.end_date,
       e.registration_deadline, e.url, e.tags, e.is_online, e.city
from events e where e.id = $1;

-- name: InsertEvent :one
insert into events (type, title, description, organizer, start_date, end_date, registration_deadline, url, tags,
                    is_online, city, created_by)
values (sqlc.arg(type)::event_type, sqlc.arg(title), sqlc.arg(description), sqlc.arg(organizer), sqlc.arg(start_date),
        sqlc.arg(end_date), sqlc.narg(registration_deadline), sqlc.narg(url), sqlc.arg(tags), sqlc.arg(is_online),
        sqlc.narg(city), sqlc.arg(created_by))
returning id;

-- name: UpdateEvent :execrows
update events
set type = sqlc.arg(type)::event_type, title = sqlc.arg(title), description = sqlc.arg(description),
    organizer = sqlc.arg(organizer), start_date = sqlc.arg(start_date), end_date = sqlc.arg(end_date),
    registration_deadline = sqlc.narg(registration_deadline), url = sqlc.narg(url), tags = sqlc.arg(tags),
    is_online = sqlc.arg(is_online), city = sqlc.narg(city)
where id = sqlc.arg(id);

-- name: DeleteEvent :execrows
delete from events where id = $1;
