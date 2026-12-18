-- +goose Up
create type user_role as enum ('STUDENT', 'TEACHER', 'ADVISOR', 'DEAN');

create table users (
    id            uuid primary key default gen_random_uuid(),
    email         text not null unique check (email = lower(email)),
    password_hash text not null,
    full_name     text not null,
    role          user_role not null,
    locale        text not null default 'ru' check (locale in ('ru', 'kk', 'en')),
    created_at    timestamptz not null default now()
);

create table faculties (
    id         uuid primary key default gen_random_uuid(),
    name       text not null,
    created_at timestamptz not null default now()
);

create table groups (
    id         uuid primary key default gen_random_uuid(),
    name       text not null unique,
    faculty_id uuid not null references faculties (id) on delete restrict,
    course     int not null check (course between 1 and 4),
    advisor_id uuid references users (id) on delete restrict,
    created_at timestamptz not null default now()
);

create table student_profiles (
    user_id         uuid primary key references users (id) on delete restrict,
    group_id        uuid not null references groups (id) on delete restrict,
    student_number  text not null unique,
    enrollment_year int not null,
    created_at      timestamptz not null default now()
);
create index student_profiles_group_id_idx on student_profiles (group_id);

create table teacher_profiles (
    user_id    uuid primary key references users (id) on delete restrict,
    faculty_id uuid not null references faculties (id) on delete restrict,
    position   text not null,
    created_at timestamptz not null default now()
);

-- +goose Down
drop table teacher_profiles;
drop table student_profiles;
drop table groups;
drop table faculties;
drop table users;
drop type user_role;
