-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "connectionproviderstate_silent_since" to table: "connection_provider_state"
DROP INDEX CONCURRENTLY IF EXISTS "connectionproviderstate_silent_since";
CREATE INDEX CONCURRENTLY "connectionproviderstate_silent_since" ON "connection_provider_state" ("silent_since") WHERE (silent_since IS NOT NULL);

-- +goose Down
-- reverse: create index "connectionproviderstate_silent_since" to table: "connection_provider_state"
DROP INDEX CONCURRENTLY IF EXISTS "connectionproviderstate_silent_since";
