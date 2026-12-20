-- +goose NO TRANSACTION
-- +goose Up
-- create index "automationversion_workspace_id_trigger_segment_id" to table: "automation_versions"
CREATE INDEX CONCURRENTLY "automationversion_workspace_id_trigger_segment_id" ON "automation_versions" ("workspace_id", "trigger_segment_id");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "automation_versions" VALIDATE CONSTRAINT "automation_versions_segments_trigger_segment";

-- +goose Down
-- validation has no reverse
SELECT 1;
-- reverse: create index "automationversion_workspace_id_trigger_segment_id" to table: "automation_versions"
DROP INDEX CONCURRENTLY "automationversion_workspace_id_trigger_segment_id";
