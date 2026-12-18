-- +goose Up
-- A deactivated account keeps its history but can no longer sign in, and its existing session stops working.
alter table users add column is_active boolean not null default true;

-- +goose Down
alter table users drop column is_active;
