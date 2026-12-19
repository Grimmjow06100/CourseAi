ALTER TABLE lessons
  ADD COLUMN completed_at TIMESTAMPTZ;

CREATE INDEX lessons_module_completion_idx
  ON lessons(module_id, completed_at, id);
