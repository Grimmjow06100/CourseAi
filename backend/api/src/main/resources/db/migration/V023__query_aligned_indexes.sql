-- Indexes aligned with the queries the API runs (SQL audit of 2026-12-20).
-- Every statement is CONCURRENTLY, so Flyway runs this migration outside a
-- transaction and writes keep flowing while the indexes build. A failed run
-- can leave an INVALID index: drop it and run the migration again.

-- Foreign keys whose ON DELETE action scans the referencing table. Without
-- these, deleting a generation scans generation_events and generation_jobs
-- once per deleted job.
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_events_job_idx
  ON generation_events (job_id) WHERE job_id IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_jobs_parent_idx
  ON generation_jobs (parent_job_id) WHERE parent_job_id IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_jobs_supersedes_idx
  ON generation_jobs (supersedes_job_id) WHERE supersedes_job_id IS NOT NULL;

-- Owner listings sort by updated_at desc, id desc.
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_requests_owner_updated_idx
  ON generation_requests (owner_id, updated_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS courses_owner_updated_idx
  ON courses (owner_id, updated_at DESC, id DESC);

-- Active current jobs: queue capacity and dispatch checks.
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_jobs_active_idx
  ON generation_jobs (request_id)
  WHERE is_current AND status IN ('queued', 'running', 'retry_scheduled');

-- Retention purge of the result inbox.
CREATE INDEX CONCURRENTLY IF NOT EXISTS generation_result_inbox_received_idx
  ON generation_result_inbox (received_at);

-- Redundant with the indexes above or with another index's prefix.
DROP INDEX CONCURRENTLY IF EXISTS generation_requests_owner_id_idx;
DROP INDEX CONCURRENTLY IF EXISTS generation_requests_owner_created_idx;
DROP INDEX CONCURRENTLY IF EXISTS courses_owner_id_idx;

-- No query filters on these columns alone. The claim and status indexes
-- served the worker's PostgreSQL queue, which the SQS transport replaced.
DROP INDEX CONCURRENTLY IF EXISTS generation_requests_pipeline_status_idx;
DROP INDEX CONCURRENTLY IF EXISTS generation_jobs_claim_idx;
DROP INDEX CONCURRENTLY IF EXISTS generation_jobs_status_updated_idx;
DROP INDEX CONCURRENTLY IF EXISTS courses_status_idx;
DROP INDEX CONCURRENTLY IF EXISTS courses_language_idx;
DROP INDEX CONCURRENTLY IF EXISTS lesson_exercises_type_idx;
DROP INDEX CONCURRENTLY IF EXISTS lesson_exercises_difficulty_idx;
DROP INDEX CONCURRENTLY IF EXISTS lesson_quizzes_type_idx;
DROP INDEX CONCURRENTLY IF EXISTS lesson_quizzes_difficulty_idx;
