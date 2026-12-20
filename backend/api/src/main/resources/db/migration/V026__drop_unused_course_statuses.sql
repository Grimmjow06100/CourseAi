-- Course statuses written by the former Go pipeline only. Since the SQS
-- migration the API creates a course at lessons_generating and moves it to
-- content_generating, completed, failed or partial.
-- PostgreSQL cannot drop an enum value, so the type is rebuilt. Remaining
-- legacy rows map to the nearest current stage.
ALTER TYPE course_generation_status RENAME TO course_generation_status_legacy;

CREATE TYPE course_generation_status AS ENUM (
  'lessons_generating',
  'content_generating',
  'completed',
  'failed',
  'partial'
);

ALTER TABLE courses ALTER COLUMN status DROP DEFAULT;
ALTER TABLE courses
  ALTER COLUMN status TYPE course_generation_status USING (
    CASE status::text
      WHEN 'analysis_pending' THEN 'lessons_generating'
      WHEN 'analysis_completed' THEN 'lessons_generating'
      WHEN 'architecture_generating' THEN 'lessons_generating'
      WHEN 'structure_generated' THEN 'lessons_generating'
      WHEN 'lessons_generated' THEN 'content_generating'
      ELSE status::text
    END
  )::course_generation_status;
ALTER TABLE courses ALTER COLUMN status SET DEFAULT 'lessons_generating';

DROP TYPE course_generation_status_legacy;
