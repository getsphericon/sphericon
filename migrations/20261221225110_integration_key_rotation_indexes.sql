-- +goose NO TRANSACTION
-- +goose Up
-- create index "integrations_previous_ingest_key_key" to table: "integrations"
CREATE UNIQUE INDEX CONCURRENTLY "integrations_previous_ingest_key_key" ON "integrations" ("previous_ingest_key");

-- +goose Down
-- reverse: create index "integrations_previous_ingest_key_key" to table: "integrations"
DROP INDEX CONCURRENTLY "integrations_previous_ingest_key_key";
