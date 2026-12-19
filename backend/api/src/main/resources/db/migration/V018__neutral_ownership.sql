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
