-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "connectionproviderstate_silence_started_at" to table: "connection_provider_state"
DROP INDEX CONCURRENTLY IF EXISTS "connectionproviderstate_silence_started_at";
CREATE INDEX CONCURRENTLY "connectionproviderstate_silence_started_at" ON "connection_provider_state" ("silence_started_at") WHERE (silence_started_at IS NOT NULL);

-- +goose Down
-- reverse: create index "connectionproviderstate_silence_started_at" to table: "connection_provider_state"
DROP INDEX CONCURRENTLY IF EXISTS "connectionproviderstate_silence_started_at";
