-- +goose NO TRANSACTION
-- +goose Up
-- create index "customfield_workspace_id_created_at_id" to table: "custom_fields"
CREATE INDEX CONCURRENTLY "customfield_workspace_id_created_at_id" ON "custom_fields" ("workspace_id", "created_at", "id");

-- +goose Down
-- reverse: create index "customfield_workspace_id_created_at_id" to table: "custom_fields"
DROP INDEX CONCURRENTLY "customfield_workspace_id_created_at_id";
