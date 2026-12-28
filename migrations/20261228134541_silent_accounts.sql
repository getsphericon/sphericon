-- +goose Up
-- modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" ADD COLUMN "silent_since" timestamptz NULL, ADD COLUMN "silent_heard_at" timestamptz NULL, ADD COLUMN "silent_waiting_until" timestamptz NULL, ADD COLUMN "silence_reported_at" timestamptz NULL, ADD COLUMN "silence_told_at" timestamptz NULL, ADD COLUMN "stop_told_at" timestamptz NULL;
-- create index "connectionproviderstate_silent_since" to table: "connection_provider_state"
CREATE INDEX "connectionproviderstate_silent_since" ON "connection_provider_state" ("silent_since") WHERE (silent_since IS NOT NULL);

-- +goose Down
-- reverse: create index "connectionproviderstate_silent_since" to table: "connection_provider_state"
DROP INDEX "connectionproviderstate_silent_since";
-- reverse: modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" DROP COLUMN "stop_told_at", DROP COLUMN "silence_told_at", DROP COLUMN "silence_reported_at", DROP COLUMN "silent_waiting_until", DROP COLUMN "silent_heard_at", DROP COLUMN "silent_since";
