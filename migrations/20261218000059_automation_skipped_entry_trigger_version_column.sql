-- +goose Up
ALTER TABLE "automation_skipped_entries" ADD COLUMN "trigger_version_id" bigint NULL;

-- +goose Down
ALTER TABLE "automation_skipped_entries" DROP COLUMN "trigger_version_id";
