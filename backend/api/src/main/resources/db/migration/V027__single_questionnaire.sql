-- One closed questionnaire per request, answered once, then a finalization.
-- The brief, the session documents and the job kinds change shape. The project
-- owner decided on 2026-12-26 to restart from empty databases instead of
-- converting them, so this deletes every generation and its course.
DELETE FROM generation_requests;

-- PostgreSQL cannot drop an enum value, so the type is rebuilt.
ALTER TABLE generation_jobs DROP CONSTRAINT generation_jobs_target_check;
ALTER TYPE generation_job_kind RENAME TO generation_job_kind_legacy;
CREATE TYPE generation_job_kind AS ENUM (
  'brief_questionnaire', 'brief_finalize', 'architecture', 'lesson_plan', 'lesson_content',
  'module_content', 'finalize_course'
);
ALTER TABLE generation_jobs
  ALTER COLUMN kind TYPE generation_job_kind USING kind::text::generation_job_kind;
DROP TYPE generation_job_kind_legacy;
ALTER TABLE generation_jobs ADD CONSTRAINT generation_jobs_target_check
  CHECK (target_id IS NOT NULL OR kind IN ('brief_questionnaire', 'brief_finalize', 'architecture'));

ALTER TABLE generation_events DROP CONSTRAINT generation_events_kind_check;
ALTER TABLE generation_events ADD CONSTRAINT generation_events_kind_check
  CHECK (kind IN ('brief_questionnaire', 'brief_finalize', 'architecture', 'lesson_plan', 'lesson_content',
                  'module_content', 'finalize_course', 'pipeline'));

ALTER TABLE requirements_sessions DROP CONSTRAINT requirements_sessions_status_check;
ALTER TABLE requirements_sessions ADD CONSTRAINT requirements_sessions_status_check
  CHECK (status IN ('analyzing', 'awaiting_answer', 'finalizing', 'ready_for_confirmation', 'completed',
                    'out_of_scope', 'cancelled', 'failed'));
