-- name: ClaimGenerationJobDelivery :one
WITH request_lock AS MATERIALIZED (
  SELECT r.id, r.generation_attempt
  FROM generation_requests r JOIN generation_jobs j ON j.request_id = r.id
  WHERE j.id = $1::uuid
  FOR UPDATE OF r
), locked_job AS MATERIALIZED (
  SELECT j.id, j.available_at
  FROM request_lock r JOIN generation_jobs j
    ON j.request_id = r.id AND j.generation_attempt = r.generation_attempt
  WHERE j.id = $1::uuid AND j.dispatch_seq = $2::bigint AND j.is_current
    AND j.status IN ('queued', 'retry_scheduled') AND j.attempt_count < j.max_attempts
  FOR UPDATE OF j
)
UPDATE generation_jobs AS job
SET status = 'running',
    attempt_count = job.attempt_count + 1,
    locked_by = $3,
    locked_until = clock_timestamp() + make_interval(secs => $4::double precision / 1000000),
    started_at = COALESCE(job.started_at, clock_timestamp()),
    updated_at = clock_timestamp(),
    last_error_code = NULL,
    last_error_message = NULL
FROM locked_job
WHERE job.id = locked_job.id AND locked_job.available_at <= clock_timestamp()
RETURNING job.*;

-- name: InspectGenerationJobDelivery :one
SELECT j.dispatch_seq, j.status, j.attempt_count, j.max_attempts,
       j.is_current, j.generation_attempt, r.generation_attempt AS request_attempt
FROM generation_jobs j JOIN generation_requests r ON r.id = j.request_id
WHERE j.id = @job_id;

-- name: AcquireGenerationJobPublications :many
WITH due AS MATERIALIZED (
  SELECT o.job_id, o.dispatch_seq, j.trace_parent, j.request_id
  FROM generation_job_outbox o
  JOIN generation_jobs j ON (j.id, j.dispatch_seq) = (o.job_id, o.dispatch_seq)
  JOIN generation_requests r ON r.id = j.request_id
  WHERE ((o.state = 'pending' AND o.publish_after <= statement_timestamp())
      OR (o.state = 'publishing' AND o.lease_until <= statement_timestamp()))
    AND j.is_current AND j.generation_attempt = r.generation_attempt
    AND j.status IN ('queued', 'retry_scheduled') AND j.attempt_count < j.max_attempts
    AND j.available_at <= statement_timestamp()
  ORDER BY o.publish_after, o.job_id, o.dispatch_seq
  LIMIT $1::int FOR UPDATE OF o SKIP LOCKED
)
UPDATE generation_job_outbox AS outbox
SET state = 'publishing',
    attempts = outbox.attempts + 1,
    lease_token = gen_random_uuid(),
    lease_until = clock_timestamp() + make_interval(secs => $2::double precision / 1000000)
FROM due
WHERE (outbox.job_id, outbox.dispatch_seq) = (due.job_id, due.dispatch_seq)
RETURNING outbox.job_id, outbox.dispatch_seq, outbox.lease_token::uuid AS token, outbox.attempts,
          due.trace_parent, due.request_id;

-- name: GetGenerationOutboxMetrics :one
SELECT count(*)::bigint AS pending,
       COALESCE(EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - min(j.available_at) FILTER (
         WHERE j.available_at <= CURRENT_TIMESTAMP
       ))), 0)::double precision AS oldest_due_seconds
FROM generation_job_outbox o
JOIN generation_jobs j ON (j.id, j.dispatch_seq) = (o.job_id, o.dispatch_seq)
WHERE o.state IN ('pending', 'publishing') AND j.is_current
  AND j.status IN ('queued', 'retry_scheduled') AND j.attempt_count < j.max_attempts;

-- name: MarkGenerationJobPublicationSent :execrows
WITH locked_publication AS MATERIALIZED (
  SELECT o.job_id, o.dispatch_seq, o.lease_until FROM generation_job_outbox o
  WHERE o.job_id = $1::uuid AND o.dispatch_seq = $2::bigint
    AND o.state = 'publishing' AND o.lease_token = $3::uuid
  FOR UPDATE
)
UPDATE generation_job_outbox AS outbox
SET state = 'published', published_at = clock_timestamp(), lease_token = NULL, lease_until = NULL
FROM locked_publication
WHERE (outbox.job_id, outbox.dispatch_seq) = (locked_publication.job_id, locked_publication.dispatch_seq)
  AND locked_publication.lease_until > clock_timestamp();

-- name: RescheduleGenerationJobPublication :execrows
WITH locked_publication AS MATERIALIZED (
  SELECT o.job_id, o.dispatch_seq, o.lease_until FROM generation_job_outbox o
  WHERE o.job_id = $1::uuid AND o.dispatch_seq = $2::bigint
    AND o.state = 'publishing' AND o.lease_token = $3::uuid
  FOR UPDATE
)
UPDATE generation_job_outbox AS outbox
SET state = 'pending',
    publish_after = clock_timestamp() + make_interval(secs => $4::double precision / 1000000),
    lease_token = NULL,
    lease_until = NULL
FROM locked_publication
WHERE (outbox.job_id, outbox.dispatch_seq) = (locked_publication.job_id, locked_publication.dispatch_seq)
  AND locked_publication.lease_until > clock_timestamp();

-- name: RepairGenerationJobPublications :execrows
WITH source AS MATERIALIZED (
  SELECT j.id, j.dispatch_seq, j.available_at
  FROM generation_jobs j JOIN generation_requests r ON r.id = j.request_id
  LEFT JOIN generation_job_outbox o ON (o.job_id, o.dispatch_seq) = (j.id, j.dispatch_seq)
  WHERE j.is_current AND j.generation_attempt = r.generation_attempt
    AND j.status IN ('queued', 'retry_scheduled') AND j.attempt_count < j.max_attempts
    AND j.available_at <= statement_timestamp()
    AND (o.job_id IS NULL OR (o.state = 'published'
      AND o.published_at <= statement_timestamp() - make_interval(secs => $1::double precision / 1000000)))
  ORDER BY COALESCE(o.published_at, j.available_at), j.id
  LIMIT $2::int FOR UPDATE OF j SKIP LOCKED
)
INSERT INTO generation_job_outbox (job_id, dispatch_seq, publish_after)
SELECT id, dispatch_seq, available_at FROM source
ON CONFLICT (job_id, dispatch_seq) DO UPDATE
SET state = 'pending', publish_after = clock_timestamp(), published_at = NULL
WHERE generation_job_outbox.state = 'published'
  AND generation_job_outbox.published_at <= statement_timestamp() - make_interval(secs => $1::double precision / 1000000);

-- name: PurgeGenerationJobPublicationsBefore :execrows
WITH old AS (
  SELECT o.job_id, o.dispatch_seq
  FROM generation_job_outbox o
  JOIN generation_jobs j ON j.id = o.job_id
  JOIN generation_requests r ON r.id = j.request_id
  WHERE COALESCE(o.published_at, o.created_at) < @cutoff
    AND (o.dispatch_seq <> j.dispatch_seq OR NOT j.is_current OR j.generation_attempt <> r.generation_attempt
      OR j.status IN ('completed', 'failed', 'cancelled'))
  ORDER BY COALESCE(o.published_at, o.created_at), o.job_id, o.dispatch_seq
  LIMIT @limit_rows FOR UPDATE OF o SKIP LOCKED
)
DELETE FROM generation_job_outbox o
USING old
WHERE (o.job_id, o.dispatch_seq) = (old.job_id, old.dispatch_seq);
