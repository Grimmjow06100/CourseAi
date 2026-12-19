ALTER TABLE generation_requests
ADD COLUMN confirmed_brief JSONB;

ALTER TABLE generation_requests
ADD CONSTRAINT generation_requests_confirmed_brief_object_check
CHECK (confirmed_brief IS NULL OR jsonb_typeof(confirmed_brief) = 'object');

CREATE TABLE requirements_sessions (
  id UUID PRIMARY KEY,
  request_id UUID NOT NULL UNIQUE
    REFERENCES generation_requests(id) ON DELETE CASCADE,
  version INTEGER NOT NULL CHECK (version > 0),
  status TEXT NOT NULL,
  payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX requirements_sessions_status_updated_idx
ON requirements_sessions(status, updated_at, request_id);

CREATE TABLE generation_analyses (
  id UUID PRIMARY KEY,
  request_id UUID NOT NULL
    REFERENCES generation_requests(id) ON DELETE CASCADE,
  version INTEGER NOT NULL CHECK (version > 0),
  based_on_requirements_version INTEGER NOT NULL CHECK (based_on_requirements_version > 0),
  decision TEXT NOT NULL,
  payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  raw_output JSONB NOT NULL,
  prompt_version TEXT NOT NULL CHECK (btrim(prompt_version) <> ''),
  completed_at TIMESTAMPTZ NOT NULL,
  UNIQUE (request_id, version)
);

CREATE INDEX generation_analyses_request_completed_idx
ON generation_analyses(request_id, completed_at DESC, id DESC);

DROP TRIGGER IF EXISTS generation_request_revision ON generation_requests;
DROP FUNCTION IF EXISTS record_generation_request_event();

CREATE FUNCTION record_generation_request_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND (NEW.pipeline_status, NEW.current_step, NEW.generation_attempt, NEW.confirmed_brief)
    IS NOT DISTINCT FROM (OLD.pipeline_status, OLD.current_step, OLD.generation_attempt, OLD.confirmed_brief)
    THEN RETURN NEW; END IF;
  NEW.tracking_revision := NEW.tracking_revision + 1;
  RETURN NEW;
END $$;

CREATE TRIGGER generation_request_revision BEFORE INSERT OR UPDATE ON generation_requests
  FOR EACH ROW EXECUTE FUNCTION record_generation_request_event();

ALTER TABLE generation_requests
DROP CONSTRAINT IF EXISTS generation_requests_confirmed_brief_check,
DROP CONSTRAINT IF EXISTS generation_requests_clarification_version_check,
DROP CONSTRAINT IF EXISTS generation_requests_confirmed_goals_array_check,
DROP CONSTRAINT IF EXISTS generation_requests_answers_array_check,
DROP CONSTRAINT IF EXISTS generation_requests_questions_array_check,
DROP COLUMN progress_percent,
DROP COLUMN is_out_of_scope,
DROP COLUMN error_message,
DROP COLUMN warning_message,
DROP COLUMN suggested_title,
DROP COLUMN short_synopsis,
DROP COLUMN detected_current_level,
DROP COLUMN detected_target_level,
DROP COLUMN detected_goal,
DROP COLUMN detected_language,
DROP COLUMN clarification_questions,
DROP COLUMN clarification_answers,
DROP COLUMN analysis_completed_at,
DROP COLUMN confirmed_title,
DROP COLUMN confirmed_synopsis,
DROP COLUMN confirmed_current_level,
DROP COLUMN confirmed_target_level,
DROP COLUMN confirmed_goals,
DROP COLUMN confirmed_language,
DROP COLUMN brief_confirmed_at,
DROP COLUMN clarifications_submitted_at,
DROP COLUMN clarification_version,
DROP COLUMN raw_analysis_output;
