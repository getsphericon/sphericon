-- +goose Up
-- modify "integrations" table
ALTER TABLE "integrations" ADD COLUMN "previous_ingest_key" character varying NULL, ADD COLUMN "key_rotated_at" timestamptz NULL, ADD COLUMN "previous_ingest_key_expires_at" timestamptz NULL;
-- create index "integrations_previous_ingest_key_key" to table: "integrations"
CREATE UNIQUE INDEX "integrations_previous_ingest_key_key" ON "integrations" ("previous_ingest_key");

-- +goose Down
-- reverse: create index "integrations_previous_ingest_key_key" to table: "integrations"
DROP INDEX "integrations_previous_ingest_key_key";
-- reverse: modify "integrations" table
ALTER TABLE "integrations" DROP COLUMN "previous_ingest_key_expires_at", DROP COLUMN "key_rotated_at", DROP COLUMN "previous_ingest_key";
