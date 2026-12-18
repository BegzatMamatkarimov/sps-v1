-- +goose Up
create type grade_kind as enum ('RK1', 'RK2', 'EXAM');
create type attendance_status as enum ('PRESENT', 'ABSENT', 'LATE', 'EXCUSED');
-- Created here because achievement_points needs them; used again by achievements in 0004.
create type achievement_type as enum ('HACKATHON', 'OLYMPIAD', 'CERTIFICATE', 'PUBLICATION', 'SPORT');
create type achievement_level as enum ('PARTICIPANT', 'FINALIST', 'PRIZE', 'WINNER');

create table semesters (
    id         uuid primary key default gen_random_uuid(),
    name       text not null,
    start_date date not null,
    end_date   date not null check (end_date > start_date),
    is_current boolean not null default false,
    created_at timestamptz not null default now()
);
create unique index semesters_one_current_idx on semesters (is_current) where is_current;

create table subjects (
    id         uuid primary key default gen_random_uuid(),
    code       text not null unique,
    name       text not null,
    credits    int not null check (credits between 1 and 10),
    created_at timestamptz not null default now()
);

create table offerings (
    id          uuid primary key default gen_random_uuid(),
    subject_id  uuid not null references subjects (id) on delete restrict,
    group_id    uuid not null references groups (id) on delete restrict,
    teacher_id  uuid not null references users (id) on delete restrict,
    semester_id uuid not null references semesters (id) on delete restrict,
    created_at  timestamptz not null default now(),
    unique (subject_id, group_id, semester_id)
);

create table grades (
    id          uuid primary key default gen_random_uuid(),
    student_id  uuid not null references users (id) on delete restrict,
    offering_id uuid not null references offerings (id) on delete restrict,
    kind        grade_kind not null,
    score       numeric(5, 2) not null check (score between 0 and 100),
    updated_by  uuid references users (id) on delete restrict,
    updated_at  timestamptz not null default now(),
    created_at  timestamptz not null default now(),
    unique (student_id, offering_id, kind)
);
create index grades_offering_id_idx on grades (offering_id);
create index grades_student_id_idx on grades (student_id);

create table attendance (
    id          uuid primary key default gen_random_uuid(),
    student_id  uuid not null references users (id) on delete restrict,
    offering_id uuid not null references offerings (id) on delete restrict,
    date        date not null,
    status      attendance_status not null,
    created_at  timestamptz not null default now(),
    unique (student_id, offering_id, date)
);
create index attendance_offering_date_idx on attendance (offering_id, date);
create index attendance_student_id_idx on attendance (student_id);

create table grade_scale (
    min_score  int primary key check (min_score between 0 and 100),
    max_score  int not null check (max_score between 0 and 100),
    letter     text not null,
    points     numeric(3, 2) not null,
    created_at timestamptz not null default now(),
    check (max_score >= min_score)
);

create table achievement_points (
    type       achievement_type not null,
    level      achievement_level not null,
    points     int not null check (points >= 0),
    created_at timestamptz not null default now(),
    primary key (type, level)
);

create table settings (
    key        text primary key,
    value      jsonb not null,
    created_at timestamptz not null default now()
);

-- +goose Down
drop table settings;
drop table achievement_points;
drop table grade_scale;
drop table attendance;
drop table grades;
drop table offerings;
drop table subjects;
drop table semesters;
drop type achievement_level;
drop type achievement_type;
drop type attendance_status;
drop type grade_kind;
