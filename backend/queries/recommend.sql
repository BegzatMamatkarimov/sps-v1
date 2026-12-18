-- Tags of every subject (migration 0007): events are recommended by matching them with the tags of a student's strong subjects.
-- name: ListSubjectTags :many
select code, tags from subjects;
