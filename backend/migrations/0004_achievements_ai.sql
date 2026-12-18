-- +goose Up
create type achievement_status as enum ('PENDING', 'APPROVED', 'REJECTED');
create type event_type as enum ('HACKATHON', 'OLYMPIAD', 'CONFERENCE', 'OTHER');
create type chat_role as enum ('user', 'assistant', 'tool');

create table files (
    id            uuid primary key default gen_random_uuid(),
    owner_id      uuid not null references users (id) on delete restrict,
    original_name text not null,
    mime          text not null,
    size_bytes    bigint not null check (size_bytes >= 0),
    storage_path  text not null,
    created_at    timestamptz not null default now()
);

create table events (
    id                    uuid primary key default gen_random_uuid(),
    type                  event_type not null,
    title                 text not null,
    description           text not null default '',
    organizer             text not null,
    start_date            date not null,
    end_date              date not null,
    registration_deadline date,
    url                   text,
    tags                  text[] not null default '{}',
    is_online             boolean not null default false,
    city                  text,
    created_by            uuid references users (id) on delete restrict,
    created_at            timestamptz not null default now(),
    check (end_date >= start_date)
);
create index events_start_date_idx on events (start_date);

create table achievements (
    id             uuid primary key default gen_random_uuid(),
    student_id     uuid not null references users (id) on delete restrict,
    type           achievement_type not null,
    title          text not null,
    date           date not null,
    level          achievement_level not null,
    description    text,
    file_id        uuid references files (id) on delete restrict,
    event_id       uuid references events (id) on delete set null,
    status         achievement_status not null default 'PENDING',
    points         int not null default 0 check (points >= 0),
    reviewed_by    uuid references users (id) on delete restrict,
    reviewed_at    timestamptz,
    review_comment text,
    created_at     timestamptz not null default now()
);
create index achievements_student_id_idx on achievements (student_id);
create index achievements_status_idx on achievements (status);

create table hackathon_details (
    achievement_id      uuid primary key references achievements (id) on delete cascade,
    team_name           text not null,
    team_members        text[] not null default '{}',
    project_name        text not null,
    project_description text,
    github_url          text,
    demo_url            text,
    created_at          timestamptz not null default now()
);

create table chat_sessions (
    id         uuid primary key default gen_random_uuid(),
    user_id    uuid not null references users (id) on delete cascade,
    title      text not null,
    created_at timestamptz not null default now()
);

create table chat_messages (
    id         uuid primary key default gen_random_uuid(),
    session_id uuid not null references chat_sessions (id) on delete cascade,
    role       chat_role not null,
    content    text not null,
    provider   text,
    model      text,
    created_at timestamptz not null default now()
);
create index chat_messages_session_created_idx on chat_messages (session_id, created_at);

-- +goose Down
drop table chat_messages;
drop table chat_sessions;
drop table hackathon_details;
drop table achievements;
drop table events;
drop table files;
drop type chat_role;
drop type event_type;
drop type achievement_status;
