-- +goose NO TRANSACTION
-- +goose Up
-- drop index "automation_occurrence_cursors_workspace_id_id" from table: "automation_occurrence_cursors": only the Segment observations' foreign key needed it, and their table is gone
DROP INDEX CONCURRENTLY "automation_occurrence_cursors_workspace_id_id";

-- +goose Down
-- reverse: drop index "automation_occurrence_cursors_workspace_id_id" from table: "automation_occurrence_cursors"
CREATE UNIQUE INDEX CONCURRENTLY "automation_occurrence_cursors_workspace_id_id" ON "automation_occurrence_cursors" ("workspace_id", "id");
