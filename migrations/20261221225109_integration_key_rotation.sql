-- +goose Up
-- modify "integrations" table
ALTER TABLE "integrations" ADD COLUMN "previous_ingest_key" character varying NULL, ADD COLUMN "key_rotated_at" timestamptz NULL, ADD COLUMN "previous_ingest_key_expires_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "integrations" table
ALTER TABLE "integrations" DROP COLUMN "previous_ingest_key_expires_at", DROP COLUMN "key_rotated_at", DROP COLUMN "previous_ingest_key";
