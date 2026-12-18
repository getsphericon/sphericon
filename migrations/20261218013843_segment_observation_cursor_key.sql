-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY "automation_occurrence_cursors_workspace_id_id" ON "automation_occurrence_cursors" ("workspace_id", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "automation_occurrence_cursors_workspace_id_id";
