-- +goose Up
-- Preserve instants across API/worker time zones and avoid millisecond rounding
-- moving a newly created request into the future. Existing naive timestamps
-- are interpreted as UTC, the historical deployment convention.
ALTER TABLE generation_requests
  ALTER COLUMN created_at TYPE TIMESTAMPTZ USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN started_at TYPE TIMESTAMPTZ USING started_at AT TIME ZONE 'UTC',
  ALTER COLUMN completed_at TYPE TIMESTAMPTZ USING completed_at AT TIME ZONE 'UTC';

-- +goose Down
ALTER TABLE generation_requests
  ALTER COLUMN created_at TYPE TIMESTAMP(3) USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE TIMESTAMP(3) USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN started_at TYPE TIMESTAMP(3) USING started_at AT TIME ZONE 'UTC',
  ALTER COLUMN completed_at TYPE TIMESTAMP(3) USING completed_at AT TIME ZONE 'UTC';
