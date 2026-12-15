-- +goose NO TRANSACTION
-- +goose Up
-- create index "automation_runs_workspace_automation_enrolling_step" to table: "automation_runs"
CREATE UNIQUE INDEX CONCURRENTLY "automation_runs_workspace_automation_enrolling_step" ON "automation_runs" ("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id");
-- create index "automation_skipped_entries_workspace_automation_enrolling_step" to table: "automation_skipped_entries"
CREATE UNIQUE INDEX CONCURRENTLY "automation_skipped_entries_workspace_automation_enrolling_step" ON "automation_skipped_entries" ("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id");

-- +goose Down
-- reverse: create index "automation_skipped_entries_workspace_automation_enrolling_step" to table: "automation_skipped_entries"
DROP INDEX CONCURRENTLY "automation_skipped_entries_workspace_automation_enrolling_step";
-- reverse: create index "automation_runs_workspace_automation_enrolling_step" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automation_runs_workspace_automation_enrolling_step";
