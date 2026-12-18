-- +goose Up
-- Stage F-E: the weekly timetable. A slot repeats every week of the semester of its offering; there is no
-- slot type and no odd/even week. Slots go away with their offering.
create table schedule_slots (
    id          uuid primary key default gen_random_uuid(),
    offering_id uuid not null references offerings (id) on delete cascade,
    weekday     smallint not null check (weekday between 1 and 6),
    starts_at   time not null,
    ends_at     time not null,
    room        text,
    created_at  timestamptz not null default now(),
    check (ends_at > starts_at)
);
create index schedule_slots_offering_idx on schedule_slots (offering_id);
create index schedule_slots_day_idx on schedule_slots (weekday, starts_at);

-- +goose Down
drop table schedule_slots;
