-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "events" VALIDATE CONSTRAINT "events_automation_step_check";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_automation_versions_automation_version";
-- create index "event_workspace_id_automation_version_id_automation_step_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_automation_version_id_automation_step_id" ON "events" ("workspace_id", "automation_version_id", "automation_step_id") WHERE (automation_version_id IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "event_workspace_id_automation_version_id_automation_step_id";
