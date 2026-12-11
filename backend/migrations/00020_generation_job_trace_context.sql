-- +goose Up
ALTER TABLE generation_jobs
  ADD COLUMN trace_parent varchar(55);

-- +goose Down
ALTER TABLE generation_jobs
  DROP COLUMN trace_parent;
