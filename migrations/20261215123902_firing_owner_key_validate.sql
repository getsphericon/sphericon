-- +goose NO TRANSACTION
-- +goose Up
-- validate the owner key the previous migration added NOT VALID
ALTER TABLE "automation_runs" VALIDATE CONSTRAINT "automation_runs_firing_id_owner";
-- drop index "rule_firings_workspace_id_contact_id" from table: "rule_firings" (the unique key leads with the same columns)
DROP INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id";
-- drop index "automationrun_workspace_id_contact_id" from table: "automation_runs" (the new index leads with the same columns)
DROP INDEX CONCURRENTLY "automationrun_workspace_id_contact_id";

-- +goose Down
-- reverse: drop index "automationrun_workspace_id_contact_id" from table: "automation_runs"
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_contact_id" ON "automation_runs" ("workspace_id", "contact_id");
-- reverse: drop index "rule_firings_workspace_id_contact_id" from table: "rule_firings"
CREATE INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id" ON "rule_firings" ("workspace_id", "contact_id");
-- validation has no reverse
SELECT 1;
