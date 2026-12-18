---
name: sps-migration
description: Recipe for SPS database migrations with goose and sqlc regeneration. Use whenever a task creates or changes tables, enums or indexes.
---
# Migration

1. Source of truth: `docs/data-model.md`. If the task needs a column that is not there, update the doc in the same commit and add a line to `docs/decisions.md`.
2. New file `backend/migrations/<next 4-digit number>_<name>.sql` with `-- +goose Up` and `-- +goose Down`. Never edit a migration that is already on `main`.
3. Conventions: `uuid` PK `default gen_random_uuid()`, `created_at timestamptz not null default now()`, snake_case, FKs `on delete restrict` unless the doc says otherwise, check constraints for ranges, enums as PostgreSQL types.
4. Wrap multi-statement blocks that goose cannot split in `-- +goose StatementBegin/End`.
5. Apply and roll back on the test DB: `make migrate` then the down/up check from the task test.
6. If queries reference the change: update `queries/*.sql`, `make gen`, commit generated files.
7. Only one lane at a time may add migrations (see `docs/parallel.md`).
