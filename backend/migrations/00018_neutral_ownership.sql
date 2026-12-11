-- +goose Up
ALTER TABLE generation_requests DROP CONSTRAINT generation_requests_clerk_user_id_check;
ALTER TABLE courses DROP CONSTRAINT courses_clerk_user_id_check;

ALTER TABLE generation_requests RENAME COLUMN clerk_user_id TO owner_id;
ALTER TABLE courses RENAME COLUMN clerk_user_id TO owner_id;

ALTER TABLE generation_requests ADD CONSTRAINT generation_requests_owner_id_check
  CHECK (owner_id <> '' AND owner_id = btrim(owner_id));
ALTER TABLE courses ADD CONSTRAINT courses_owner_id_check
  CHECK (owner_id <> '' AND owner_id = btrim(owner_id));

ALTER INDEX generation_requests_clerk_user_id_idx RENAME TO generation_requests_owner_id_idx;
ALTER INDEX generation_requests_clerk_status_created_idx RENAME TO generation_requests_owner_status_created_idx;
ALTER INDEX generation_requests_clerk_created_id_idx RENAME TO generation_requests_owner_created_id_idx;
ALTER INDEX courses_clerk_user_id_idx RENAME TO courses_owner_id_idx;

-- +goose Down
-- The original constraints reject newer owner IDs and roll back this operation.
ALTER TABLE generation_requests DROP CONSTRAINT generation_requests_owner_id_check;
ALTER TABLE courses DROP CONSTRAINT courses_owner_id_check;

ALTER TABLE generation_requests RENAME COLUMN owner_id TO clerk_user_id;
ALTER TABLE courses RENAME COLUMN owner_id TO clerk_user_id;

ALTER TABLE generation_requests ADD CONSTRAINT generation_requests_clerk_user_id_check
  CHECK (char_length(clerk_user_id) BETWEEN 6 AND 64 AND left(clerk_user_id, 5) = 'user_' AND clerk_user_id = btrim(clerk_user_id));
ALTER TABLE courses ADD CONSTRAINT courses_clerk_user_id_check
  CHECK (char_length(clerk_user_id) BETWEEN 6 AND 64 AND left(clerk_user_id, 5) = 'user_' AND clerk_user_id = btrim(clerk_user_id));

ALTER INDEX generation_requests_owner_id_idx RENAME TO generation_requests_clerk_user_id_idx;
ALTER INDEX generation_requests_owner_status_created_idx RENAME TO generation_requests_clerk_status_created_idx;
ALTER INDEX generation_requests_owner_created_id_idx RENAME TO generation_requests_clerk_created_id_idx;
ALTER INDEX courses_owner_id_idx RENAME TO courses_clerk_user_id_idx;
