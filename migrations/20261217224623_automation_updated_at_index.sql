-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "automation_workspace_id_updated_at_id" ON "automations" ("workspace_id", "updated_at", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "automation_workspace_id_updated_at_id";
