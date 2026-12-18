-- +goose Up
-- Stage F-C: subject tags (events are recommended by matching tags) and the keys of the risk and
-- recommendation settings. Existing rows are never overwritten.
alter table subjects add column tags text[] not null default '{}';

insert into settings (key, value) values
    ('risk_method', '"RULES"'),
    ('risk_ml', '{"medium":0.35,"high":0.65}'),
    ('recommend', '{"strong_min":80,"limit":5}')
on conflict do nothing;

-- +goose Down
-- Edited values of the three settings and hand-entered subject tags are lost on rollback.
delete from settings where key in ('risk_method', 'risk_ml', 'recommend');
alter table subjects drop column tags;
