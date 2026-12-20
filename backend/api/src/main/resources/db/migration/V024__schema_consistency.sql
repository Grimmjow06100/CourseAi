-- Schema consistency (SQL audit of 2026-12-20).

-- 1. One definition of "a lesson has content", shared by the view, the
--    tracking snapshot and the API. A SQL function of this form is inlined
--    by the planner.
CREATE FUNCTION lesson_has_content(lesson uuid, content_markdown text) RETURNS boolean
LANGUAGE sql STABLE AS $$
  SELECT COALESCE(btrim(content_markdown), '') <> ''
    OR EXISTS (SELECT 1 FROM lesson_exercises e WHERE e.lesson_id = lesson)
    OR EXISTS (SELECT 1 FROM lesson_quizzes q WHERE q.lesson_id = lesson)
$$;

CREATE OR REPLACE VIEW course_content_states AS
SELECT c.id AS course_id,
  EXISTS (SELECT 1 FROM modules m WHERE m.course_id = c.id)
  AND NOT EXISTS (
    SELECT 1 FROM modules m WHERE m.course_id = c.id
    AND NOT EXISTS (SELECT 1 FROM lessons l WHERE l.module_id = m.id)
  )
  AND NOT EXISTS (
    SELECT 1 FROM modules m JOIN lessons l ON l.module_id = m.id
    WHERE m.course_id = c.id AND NOT lesson_has_content(l.id, l.content_markdown)
  ) AS content_complete
FROM courses c;

-- 2. Content tables store instants, like generation_requests since V017.
--    Existing naive values were written in UTC by the API.
ALTER TABLE courses
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE modules
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE lessons
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE lesson_exercises
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE lesson_quizzes
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;

-- 3. A course belongs to the owner of its generation request.
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM courses c JOIN generation_requests r ON r.id = c.request_id
    WHERE c.owner_id <> r.owner_id
  ) THEN
    RAISE EXCEPTION 'courses.owner_id differs from generation_requests.owner_id'
      USING HINT = 'Align the owners of the listed courses with their requests, then run the migration again.';
  END IF;
END
$$;

ALTER TABLE generation_requests
  ADD CONSTRAINT generation_requests_id_owner_key UNIQUE (id, owner_id);
ALTER TABLE courses
  ADD CONSTRAINT courses_request_owner_fkey FOREIGN KEY (request_id, owner_id)
    REFERENCES generation_requests (id, owner_id) ON DELETE CASCADE ON UPDATE CASCADE;

-- 4. Closed vocabularies for text status columns. Rows written by earlier
--    versions are checked separately: an unknown value leaves the constraint
--    NOT VALID (new rows are still checked) and logs a warning instead of
--    blocking the deployment.
ALTER TABLE requirements_sessions ADD CONSTRAINT requirements_sessions_status_check
  CHECK (status IN ('collecting', 'awaiting_answer', 'ready_for_confirmation', 'completed',
                    'out_of_scope', 'exhausted', 'failed')) NOT VALID;
ALTER TABLE generation_analyses ADD CONSTRAINT generation_analyses_decision_check
  CHECK (decision IN ('ask_questions', 'ready_for_confirmation', 'out_of_scope')) NOT VALID;
ALTER TABLE generation_events ADD CONSTRAINT generation_events_kind_check
  CHECK (kind IN ('analysis', 'architecture', 'lesson_plan', 'lesson_content', 'module_content',
                  'finalize_course', 'pipeline')) NOT VALID;
ALTER TABLE generation_events ADD CONSTRAINT generation_events_status_check
  CHECK (status IN ('queued', 'running', 'retry_scheduled', 'completed', 'failed', 'cancelled',
                    'superseded', 'awaiting_clarification', 'partial')) NOT VALID;

DO $$
DECLARE
  item record;
BEGIN
  FOR item IN SELECT * FROM (VALUES
      ('requirements_sessions', 'requirements_sessions_status_check'),
      ('generation_analyses', 'generation_analyses_decision_check'),
      ('generation_events', 'generation_events_kind_check'),
      ('generation_events', 'generation_events_status_check')) AS c(tbl, con)
  LOOP
    BEGIN
      EXECUTE format('ALTER TABLE %I VALIDATE CONSTRAINT %I', item.tbl, item.con);
    EXCEPTION WHEN check_violation THEN
      RAISE WARNING 'constraint % left NOT VALID: existing rows of % use other values', item.con, item.tbl;
    END;
  END LOOP;
END
$$;

-- 5. The content revision counter moves once per statement and request,
--    not once per inserted row: a lesson plan of N lessons was N updates of
--    the same generation_requests row in one transaction.
DROP TRIGGER generation_course_revision ON courses;
DROP TRIGGER generation_module_revision ON modules;
DROP TRIGGER generation_lesson_revision ON lessons;
DROP FUNCTION revise_generation_content();

CREATE FUNCTION revise_generation_courses() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  UPDATE generation_requests r SET tracking_revision = r.tracking_revision + 1
  WHERE r.id IN (SELECT request_id FROM changed);
  RETURN NULL;
END $$;

CREATE FUNCTION revise_generation_modules() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  UPDATE generation_requests r SET tracking_revision = r.tracking_revision + 1
  WHERE r.id IN (SELECT c.request_id FROM changed m JOIN courses c ON c.id = m.course_id);
  RETURN NULL;
END $$;

CREATE FUNCTION revise_generation_lessons() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  UPDATE generation_requests r SET tracking_revision = r.tracking_revision + 1
  WHERE r.id IN (SELECT c.request_id FROM changed l JOIN modules m ON m.id = l.module_id
                 JOIN courses c ON c.id = m.course_id);
  RETURN NULL;
END $$;

-- A trigger with a transition table handles one event, hence two per table.
CREATE TRIGGER generation_course_revision_insert AFTER INSERT ON courses
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_courses();
CREATE TRIGGER generation_course_revision_update AFTER UPDATE ON courses
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_courses();
CREATE TRIGGER generation_module_revision_insert AFTER INSERT ON modules
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_modules();
CREATE TRIGGER generation_module_revision_update AFTER UPDATE ON modules
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_modules();
CREATE TRIGGER generation_lesson_revision_insert AFTER INSERT ON lessons
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_lessons();
CREATE TRIGGER generation_lesson_revision_update AFTER UPDATE ON lessons
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION revise_generation_lessons();
