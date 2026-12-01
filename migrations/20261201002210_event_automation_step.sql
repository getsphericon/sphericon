-- +goose Up
-- modify "events" table: the columns, and their checks NOT VALID, validated by the next migration
ALTER TABLE "events" ADD COLUMN "automation_step_id" character varying NULL, ADD COLUMN "automation_version_id" bigint NULL;
ALTER TABLE "events" ADD CONSTRAINT "events_automation_step_check" CHECK (((automation_version_id IS NULL) OR (automation_step_id IS NOT NULL)) AND ((automation_step_id IS NULL) OR (broadcast_id IS NULL))) NOT VALID;
ALTER TABLE "events" ADD CONSTRAINT "events_automation_versions_automation_version" FOREIGN KEY ("workspace_id", "automation_version_id") REFERENCES "automation_versions" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_version_id) NOT VALID;

-- +goose Down
ALTER TABLE "events" DROP CONSTRAINT "events_automation_versions_automation_version", DROP COLUMN "automation_version_id", DROP COLUMN "automation_step_id", DROP CONSTRAINT "events_automation_step_check";
