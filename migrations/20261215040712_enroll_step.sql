-- +goose Up
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD COLUMN "enrolling_run_id" bigint NULL, ADD COLUMN "enrolling_step_id" uuid NULL;
-- modify "automation_skipped_entries" table
ALTER TABLE "automation_skipped_entries" ADD COLUMN "enrolling_run_id" bigint NULL, ADD COLUMN "enrolling_step_id" uuid NULL;
-- modify "automation_step_records" table
ALTER TABLE "automation_step_records" ADD COLUMN "entry_skip_reason" character varying NULL;

-- +goose Down
-- reverse: modify "automation_step_records" table
ALTER TABLE "automation_step_records" DROP COLUMN "entry_skip_reason";
-- reverse: modify "automation_skipped_entries" table
ALTER TABLE "automation_skipped_entries" DROP COLUMN "enrolling_step_id", DROP COLUMN "enrolling_run_id";
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP COLUMN "enrolling_step_id", DROP COLUMN "enrolling_run_id";
