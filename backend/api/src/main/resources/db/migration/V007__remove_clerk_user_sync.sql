-- Clerk authenticates requests directly. PostgreSQL only stores the verified
-- Clerk subject needed to own generation requests and courses.
ALTER TABLE "generation_requests"
  RENAME COLUMN "owner_subject" TO "clerk_user_id";

ALTER TABLE "generation_requests"
  DROP CONSTRAINT IF EXISTS "generation_requests_owner_subject_not_blank_check";

UPDATE "generation_requests"
SET "clerk_user_id" = 'user_legacy_unowned'
WHERE "clerk_user_id" = 'legacy_unowned';

ALTER TABLE "generation_requests"
  ADD CONSTRAINT "generation_requests_clerk_user_id_check"
    CHECK (
      char_length("clerk_user_id") BETWEEN 6 AND 64
      AND left("clerk_user_id", 5) = 'user_'
      AND "clerk_user_id" = btrim("clerk_user_id")
    );

ALTER INDEX IF EXISTS "generation_requests_owner_subject_idx"
  RENAME TO "generation_requests_clerk_user_id_idx";

ALTER TABLE "courses"
  ADD COLUMN "clerk_user_id" VARCHAR(64);

UPDATE "courses" AS course
SET "clerk_user_id" = request."clerk_user_id"
FROM "generation_requests" AS request
WHERE request."id" = course."request_id";

ALTER TABLE "courses"
  ALTER COLUMN "clerk_user_id" SET NOT NULL,
  ADD CONSTRAINT "courses_clerk_user_id_check"
    CHECK (
      char_length("clerk_user_id") BETWEEN 6 AND 64
      AND left("clerk_user_id", 5) = 'user_'
      AND "clerk_user_id" = btrim("clerk_user_id")
    );

CREATE INDEX "courses_clerk_user_id_idx"
  ON "courses" ("clerk_user_id");

DROP TABLE IF EXISTS "clerk_webhook_events";
DROP TABLE IF EXISTS "users";
