-- +goose Up
-- modify "automation_step_records" table
ALTER TABLE "automation_step_records" ADD COLUMN "effect" jsonb NULL;

-- +goose Down
-- reverse: modify "automation_step_records" table
ALTER TABLE "automation_step_records" DROP COLUMN "effect";
