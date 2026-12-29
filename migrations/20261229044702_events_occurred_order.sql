-- +goose NO TRANSACTION
-- +goose Up
-- create index "event_workspace_id_contact_id_occurred_at_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_contact_id_occurred_at_id" ON "events" ("workspace_id", "contact_id", "occurred_at", "id") WHERE (contact_id IS NOT NULL);
-- create index "event_workspace_id_occurred_at_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_occurred_at_id" ON "events" ("workspace_id", "occurred_at", "id");
-- drop index "event_workspace_id_id" from table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_id";

-- +goose Down
-- reverse: drop index "event_workspace_id_id" from table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_id" ON "events" ("workspace_id", "id");
-- reverse: create index "event_workspace_id_occurred_at_id" to table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_occurred_at_id";
-- reverse: create index "event_workspace_id_contact_id_occurred_at_id" to table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_contact_id_occurred_at_id";
