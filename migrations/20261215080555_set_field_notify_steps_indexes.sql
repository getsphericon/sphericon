-- +goose NO TRANSACTION
-- +goose Up
-- create index "notifies_workspace_run_step" to table: "notifies"
CREATE UNIQUE INDEX CONCURRENTLY "notifies_workspace_run_step" ON "notifies" ("workspace_id", "run_id", "step_id");

-- +goose Down
-- reverse: create index "notifies_workspace_run_step" to table: "notifies"
DROP INDEX CONCURRENTLY "notifies_workspace_run_step";
