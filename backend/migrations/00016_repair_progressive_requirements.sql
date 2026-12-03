-- +goose Up
-- Migration 00015 was already recorded on some environments before its
-- progressive-requirements schema was finalized. Reconcile both the legacy
-- and finalized states without changing the applied migration history.
ALTER TABLE generation_requests
ADD COLUMN IF NOT EXISTS confirmed_brief JSONB;

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'generation_requests_confirmed_brief_object_check'
      AND conrelid = 'generation_requests'::regclass
  ) THEN
    ALTER TABLE generation_requests
    ADD CONSTRAINT generation_requests_confirmed_brief_object_check
    CHECK (confirmed_brief IS NULL OR jsonb_typeof(confirmed_brief) = 'object');
  END IF;
END
$$;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS requirements_sessions (
  id UUID PRIMARY KEY,
  request_id UUID NOT NULL UNIQUE
    REFERENCES generation_requests(id) ON DELETE CASCADE,
  version INTEGER NOT NULL CHECK (version > 0),
  status TEXT NOT NULL,
  payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS requirements_sessions_status_updated_idx
ON requirements_sessions(status, updated_at, request_id);

CREATE TABLE IF NOT EXISTS generation_analyses (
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

CREATE INDEX IF NOT EXISTS generation_analyses_request_completed_idx
ON generation_analyses(request_id, completed_at DESC, id DESC);

DROP TRIGGER IF EXISTS generation_request_revision ON generation_requests;
DROP FUNCTION IF EXISTS record_generation_request_event();

-- +goose StatementBegin
CREATE FUNCTION record_generation_request_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND (NEW.pipeline_status, NEW.current_step, NEW.generation_attempt, NEW.confirmed_brief)
    IS NOT DISTINCT FROM (OLD.pipeline_status, OLD.current_step, OLD.generation_attempt, OLD.confirmed_brief)
    THEN RETURN NEW; END IF;
  NEW.tracking_revision := NEW.tracking_revision + 1;
  RETURN NEW;
END $$;
-- +goose StatementEnd

CREATE TRIGGER generation_request_revision BEFORE INSERT OR UPDATE ON generation_requests
  FOR EACH ROW EXECUTE FUNCTION record_generation_request_event();

ALTER TABLE generation_requests
DROP CONSTRAINT IF EXISTS generation_requests_confirmed_brief_check,
DROP CONSTRAINT IF EXISTS generation_requests_clarification_version_check,
DROP CONSTRAINT IF EXISTS generation_requests_confirmed_goals_array_check,
DROP CONSTRAINT IF EXISTS generation_requests_answers_array_check,
DROP CONSTRAINT IF EXISTS generation_requests_questions_array_check,
DROP COLUMN IF EXISTS progress_percent,
DROP COLUMN IF EXISTS is_out_of_scope,
DROP COLUMN IF EXISTS error_message,
DROP COLUMN IF EXISTS warning_message,
DROP COLUMN IF EXISTS suggested_title,
DROP COLUMN IF EXISTS short_synopsis,
DROP COLUMN IF EXISTS detected_current_level,
DROP COLUMN IF EXISTS detected_target_level,
DROP COLUMN IF EXISTS detected_goal,
DROP COLUMN IF EXISTS detected_language,
DROP COLUMN IF EXISTS clarification_questions,
DROP COLUMN IF EXISTS clarification_answers,
DROP COLUMN IF EXISTS analysis_completed_at,
DROP COLUMN IF EXISTS confirmed_title,
DROP COLUMN IF EXISTS confirmed_synopsis,
DROP COLUMN IF EXISTS confirmed_current_level,
DROP COLUMN IF EXISTS confirmed_target_level,
DROP COLUMN IF EXISTS confirmed_goals,
DROP COLUMN IF EXISTS confirmed_language,
DROP COLUMN IF EXISTS brief_confirmed_at,
DROP COLUMN IF EXISTS clarifications_submitted_at,
DROP COLUMN IF EXISTS clarification_version,
DROP COLUMN IF EXISTS raw_analysis_output;

-- +goose Down
-- This migration only reconciles schema drift for an already-applied 00015.
-- Reverting it would make the schema inconsistent with migration version 15.
SELECT 1;
