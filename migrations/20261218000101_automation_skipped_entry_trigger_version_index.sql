-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "automation_skipped_entries_trigger_version_owner_idx" ON "automation_skipped_entries" ("workspace_id", "trigger_version_id", "automation_id") WHERE (trigger_version_id IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "automation_skipped_entries_trigger_version_owner_idx";
