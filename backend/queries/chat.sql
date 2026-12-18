-- AI assistant chat (docs/api.md#ai). Sessions are read and deleted by (id, user_id): a foreign session is "not found".
-- The message queries take a session id only; internal/service/chat.go checks the session's owner first.

-- name: ListChatSessions :many
select s.id, s.title, coalesce(max(m.created_at), s.created_at)::timestamptz as updated_at
from chat_sessions s
left join chat_messages m on m.session_id = s.id
where s.user_id = $1
group by s.id
order by updated_at desc, s.id;

-- name: InsertChatSession :one
insert into chat_sessions (user_id, title) values ($1, '') returning id, title;

-- name: GetChatSession :one
select id, title from chat_sessions where id = $1 and user_id = $2;

-- name: DeleteChatSession :execrows
delete from chat_sessions where id = $1 and user_id = $2;

-- name: SetChatTitleIfEmpty :exec
update chat_sessions set title = $2 where id = $1 and title = '';

-- name: ListChatMessages :many
select id, role::text as role, content, provider, model, created_at
from chat_messages
where session_id = $1 and role in ('user', 'assistant')
order by created_at, id;

-- name: InsertChatMessage :one
insert into chat_messages (session_id, role, content, provider, model)
values (sqlc.arg(session_id), sqlc.arg(role)::chat_role, sqlc.arg(content), sqlc.narg(provider), sqlc.narg(model))
returning id, created_at;

-- The latest messages of a session, oldest first (the assistant needs a short window, not the whole chat).
-- name: ListRecentChatMessages :many
select id, role, content from (
    select id, role::text as role, content, created_at
    from chat_messages
    where session_id = sqlc.arg(session_id) and role in ('user', 'assistant')
    order by created_at desc, id desc
    limit sqlc.arg(row_limit)::int
) recent
order by created_at, id;
