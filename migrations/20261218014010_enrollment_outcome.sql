-- +goose Up
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD COLUMN "exit_reason" character varying NULL, ADD COLUMN "deciding_action" character varying NULL;

-- +goose Down
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP COLUMN "deciding_action", DROP COLUMN "exit_reason";
