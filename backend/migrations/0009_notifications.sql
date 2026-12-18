-- +goose Up
-- Stage F-E: in-app notices. The text is never stored: the client builds it from the kind and the payload
-- with i18n keys. student_risk_state remembers the last risk level of a student so that a change can be
-- noticed (the first computation of a student has nothing to compare with and stays silent).
create type notification_kind as enum ('ACHIEVEMENT_REVIEWED', 'RISK_CHANGED', 'EVENT_CREATED');

create table notifications (
    id         uuid primary key default gen_random_uuid(),
    user_id    uuid not null references users (id) on delete cascade,
    kind       notification_kind not null,
    payload    jsonb not null default '{}',
    read_at    timestamptz,
    created_at timestamptz not null default now()
);
create index notifications_user_created_idx on notifications (user_id, created_at desc);
create index notifications_unread_idx on notifications (user_id) where read_at is null;

create table student_risk_state (
    student_id uuid primary key references users (id) on delete cascade,
    level      text not null check (level in ('LOW', 'MEDIUM', 'HIGH')),
    method     text not null,
    updated_at timestamptz not null default now()
);

-- +goose Down
drop table student_risk_state;
drop table notifications;
drop type notification_kind;
