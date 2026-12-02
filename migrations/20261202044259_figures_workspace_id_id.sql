-- +goose NO TRANSACTION
-- +goose Up
-- The unique keys of an Automation's and a Broadcast's figures in their Workspace, which the
-- composite foreign keys of the next migration's skip tables (20261202044300) reference (ADR 0017):
-- built concurrently on the live tables, before them.
CREATE UNIQUE INDEX CONCURRENTLY "automation_figures_workspace_id_id" ON "automation_figures" ("workspace_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "broadcast_figures_workspace_id_id" ON "broadcast_figures" ("workspace_id", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "broadcast_figures_workspace_id_id";
DROP INDEX CONCURRENTLY "automation_figures_workspace_id_id";
