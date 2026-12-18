-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "automation_skipped_entries" VALIDATE CONSTRAINT "automation_skipped_entries_automation_versions_trigger_version";
ALTER TABLE "automation_skipped_entries" VALIDATE CONSTRAINT "automation_skipped_entries_trigger_version_id_owner";

-- +goose Down
-- The earlier migration removes the validated constraint.
SELECT 1;
