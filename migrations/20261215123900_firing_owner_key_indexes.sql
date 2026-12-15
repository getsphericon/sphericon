-- +goose NO TRANSACTION
-- +goose Up
-- create index "rule_firings_workspace_id_contact_id_id" to table: "rule_firings"
CREATE UNIQUE INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id_id" ON "rule_firings" ("workspace_id", "contact_id", "id");
-- create index "automationrun_workspace_id_contact_id_firing_id" to table: "automation_runs"
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_contact_id_firing_id" ON "automation_runs" ("workspace_id", "contact_id", "firing_id");

-- +goose Down
-- reverse: create index "automationrun_workspace_id_contact_id_firing_id" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automationrun_workspace_id_contact_id_firing_id";
-- reverse: create index "rule_firings_workspace_id_contact_id_id" to table: "rule_firings"
DROP INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id_id";
