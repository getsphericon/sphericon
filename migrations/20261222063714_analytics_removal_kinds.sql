-- +goose Up
-- modify "analytics_removals" table
ALTER TABLE "analytics_removals" DROP COLUMN "contact_id", ADD COLUMN "kind" character varying NOT NULL, ADD COLUMN "subject_id" bigint NULL;

-- +goose Down
-- reverse: modify "analytics_removals" table
ALTER TABLE "analytics_removals" DROP COLUMN "subject_id", DROP COLUMN "kind", ADD COLUMN "contact_id" bigint NULL;
