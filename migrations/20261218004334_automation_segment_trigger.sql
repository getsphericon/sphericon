-- +goose Up
-- modify "automation_versions" table
ALTER TABLE "automation_versions" ADD COLUMN "trigger_segment" jsonb NULL;

-- +goose Down
-- reverse: modify "automation_versions" table
ALTER TABLE "automation_versions" DROP COLUMN "trigger_segment";
