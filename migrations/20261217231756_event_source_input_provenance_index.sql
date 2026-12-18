-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "event_workspace_id_event_source_input_id" ON "events" ("workspace_id", "event_source_input_id") WHERE (event_source_input_id IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "event_workspace_id_event_source_input_id";
