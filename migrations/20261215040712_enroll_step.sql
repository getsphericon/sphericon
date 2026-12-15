-- +goose NO TRANSACTION
-- +goose Up
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD COLUMN "enrolling_run_id" bigint NULL, ADD COLUMN "enrolling_step_id" uuid NULL;
-- create index "automation_runs_workspace_automation_enrolling_step" to table: "automation_runs"
CREATE UNIQUE INDEX CONCURRENTLY "automation_runs_workspace_automation_enrolling_step" ON "automation_runs" ("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id");
-- modify "automation_skipped_entries" table
ALTER TABLE "automation_skipped_entries" ADD COLUMN "enrolling_run_id" bigint NULL, ADD COLUMN "enrolling_step_id" uuid NULL;
-- create index "automation_skipped_entries_workspace_automation_enrolling_step" to table: "automation_skipped_entries"
CREATE UNIQUE INDEX CONCURRENTLY "automation_skipped_entries_workspace_automation_enrolling_step" ON "automation_skipped_entries" ("workspace_id", "automation_id", "enrolling_run_id", "enrolling_step_id");
-- modify "automation_step_records" table
ALTER TABLE "automation_step_records" ADD COLUMN "entry_skip_reason" character varying NULL;

-- +goose Down
-- reverse: modify "automation_step_records" table
ALTER TABLE "automation_step_records" DROP COLUMN "entry_skip_reason";
-- reverse: create index "automation_skipped_entries_workspace_automation_enrolling_step" to table: "automation_skipped_entries"
DROP INDEX CONCURRENTLY "automation_skipped_entries_workspace_automation_enrolling_step";
-- reverse: modify "automation_skipped_entries" table
ALTER TABLE "automation_skipped_entries" DROP COLUMN "enrolling_step_id", DROP COLUMN "enrolling_run_id";
-- reverse: create index "automation_runs_workspace_automation_enrolling_step" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automation_runs_workspace_automation_enrolling_step";
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP COLUMN "enrolling_step_id", DROP COLUMN "enrolling_run_id";
