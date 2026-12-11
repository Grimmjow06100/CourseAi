-- +goose Up
ALTER TABLE generation_jobs
  ADD COLUMN dispatch_seq bigint NOT NULL DEFAULT 1 CHECK (dispatch_seq > 0);

CREATE TABLE generation_job_outbox (
  job_id uuid NOT NULL REFERENCES generation_jobs(id) ON DELETE CASCADE,
  dispatch_seq bigint NOT NULL CHECK (dispatch_seq > 0),
  state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'publishing', 'published')),
  created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
  publish_after timestamptz NOT NULL,
  attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  lease_token uuid,
  lease_until timestamptz,
  published_at timestamptz,
  PRIMARY KEY (job_id, dispatch_seq),
  CHECK ((state = 'publishing') = (lease_token IS NOT NULL AND lease_until IS NOT NULL)),
  CHECK ((lease_token IS NULL) = (lease_until IS NULL)),
  CHECK ((state = 'published') = (published_at IS NOT NULL))
);

CREATE INDEX generation_job_outbox_pending_idx
  ON generation_job_outbox (publish_after, job_id, dispatch_seq) WHERE state = 'pending';
CREATE INDEX generation_job_outbox_expired_idx
  ON generation_job_outbox (lease_until, job_id, dispatch_seq) WHERE state = 'publishing';
CREATE INDEX generation_job_outbox_published_idx
  ON generation_job_outbox (published_at, job_id, dispatch_seq) WHERE state = 'published';

INSERT INTO generation_job_outbox (job_id, dispatch_seq, publish_after)
SELECT j.id, j.dispatch_seq, j.available_at
FROM generation_jobs j
JOIN generation_requests r ON r.id = j.request_id
WHERE j.is_current AND j.generation_attempt = r.generation_attempt
  AND j.status IN ('queued', 'retry_scheduled') AND j.attempt_count < j.max_attempts
ON CONFLICT (job_id, dispatch_seq) DO NOTHING;

-- +goose Down
DROP TABLE generation_job_outbox;
ALTER TABLE generation_jobs DROP COLUMN dispatch_seq;
