-- name: CreateRequirementsSession :one
INSERT INTO requirements_sessions (
  id, request_id, version, status, payload, created_at, updated_at
) VALUES (
  @id, @request_id, @version, @status, @payload, @created_at, @updated_at
)
RETURNING *;

-- name: UpdateRequirementsSession :one
UPDATE requirements_sessions
SET version = @version,
    status = @status,
    payload = @payload,
    updated_at = @updated_at
WHERE request_id = @request_id
RETURNING *;

-- name: GetRequirementsSessionByRequestID :one
SELECT * FROM requirements_sessions WHERE request_id = @request_id;

-- name: GetRequirementsSessionForUpdate :one
SELECT * FROM requirements_sessions WHERE request_id = @request_id FOR UPDATE;

-- name: AppendGenerationAnalysis :execrows
INSERT INTO generation_analyses (
  id, request_id, version, based_on_requirements_version, decision,
  payload, raw_output, prompt_version, completed_at
) VALUES (
  @id, @request_id, @version, @based_on_requirements_version, @decision,
  @payload, @raw_output, @prompt_version, @completed_at
)
ON CONFLICT (id) DO NOTHING;

-- name: GetLatestGenerationAnalysis :one
SELECT * FROM generation_analyses
WHERE request_id = @request_id
ORDER BY version DESC
LIMIT 1;

-- name: ListGenerationAnalyses :many
SELECT * FROM generation_analyses
WHERE request_id = @request_id
ORDER BY version, id;
