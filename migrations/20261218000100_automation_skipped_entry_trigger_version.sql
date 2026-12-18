-- +goose Up
ALTER TABLE "automation_skipped_entries" ADD COLUMN "trigger_version_id" bigint NULL;
ALTER TABLE "automation_skipped_entries" ADD CONSTRAINT "automation_skipped_entries_automation_versions_trigger_version" FOREIGN KEY ("workspace_id", "trigger_version_id") REFERENCES "automation_versions" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL ("trigger_version_id") NOT VALID;
ALTER TABLE "automation_skipped_entries" ADD CONSTRAINT "automation_skipped_entries_trigger_version_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "trigger_version_id") REFERENCES "automation_versions" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL ("trigger_version_id") NOT VALID;

-- +goose Down
ALTER TABLE "automation_skipped_entries" DROP CONSTRAINT "automation_skipped_entries_trigger_version_id_owner", DROP CONSTRAINT "automation_skipped_entries_automation_versions_trigger_version", DROP COLUMN "trigger_version_id";
