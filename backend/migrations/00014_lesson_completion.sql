-- +goose Up
ALTER TABLE lessons
  ADD COLUMN completed_at TIMESTAMPTZ;

CREATE INDEX lessons_module_completion_idx
  ON lessons(module_id, completed_at, id);

-- +goose Down
DROP INDEX lessons_module_completion_idx;
ALTER TABLE lessons DROP COLUMN completed_at;
