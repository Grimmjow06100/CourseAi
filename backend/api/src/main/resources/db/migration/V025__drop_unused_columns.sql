-- Columns that no code path writes or reads since the SQS migration
-- (SQL audit of 2026-12-20). Dropping them deletes their data.
-- V026 removes the unused values of course_generation_status.
ALTER TABLE courses DROP COLUMN IF EXISTS generation_payload;
ALTER TABLE modules DROP COLUMN IF EXISTS raw_module_output;
ALTER TABLE lesson_exercises DROP COLUMN IF EXISTS raw_ai_output;
ALTER TABLE lesson_quizzes DROP COLUMN IF EXISTS raw_ai_output;
ALTER TABLE generation_jobs
  DROP COLUMN IF EXISTS payload,
  DROP COLUMN IF EXISTS failure_handled_at;
