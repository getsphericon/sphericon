-- +goose Up
-- modify "automation_step_records" table
ALTER TABLE "automation_step_records" ADD COLUMN "effect_skip_reason" character varying NULL;
-- modify "notifies" table
ALTER TABLE "notifies" ADD COLUMN "run_id" bigint NULL, ADD COLUMN "step_id" uuid NULL;

-- +goose Down
-- reverse: modify "notifies" table
ALTER TABLE "notifies" DROP COLUMN "step_id", DROP COLUMN "run_id";
-- reverse: modify "automation_step_records" table
ALTER TABLE "automation_step_records" DROP COLUMN "effect_skip_reason";
