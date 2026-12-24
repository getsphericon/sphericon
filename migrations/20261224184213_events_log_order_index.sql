-- +goose NO TRANSACTION
-- +goose Up
-- create index "event_workspace_id_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_id" ON "events" ("workspace_id", "id");

-- +goose Down
-- reverse: create index "event_workspace_id_id" to table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_id";
