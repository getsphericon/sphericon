-- +goose NO TRANSACTION
-- +goose Up
-- The owner keys (ADR 0250) come after every Workspace key: Postgres checks the foreign keys of a row in
-- the order they were made, and a row of another Workspace is refused by the Workspace key first.
CREATE UNIQUE INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id_id" ON "rule_firings" ("workspace_id", "contact_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "automation_versions_workspace_id_automation_id_id" ON "automation_versions" ("workspace_id", "automation_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "onsite_form_versions_workspace_id_onsite_form_id_id" ON "onsite_form_versions" ("workspace_id", "onsite_form_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "automation_runs_workspace_id_automation_id_id" ON "automation_runs" ("workspace_id", "automation_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "broadcast_recipients_workspace_id_broadcast_id_id" ON "broadcast_recipients" ("workspace_id", "broadcast_id", "id");
CREATE UNIQUE INDEX CONCURRENTLY "rule_versions_workspace_id_rule_id_id" ON "rule_versions" ("workspace_id", "rule_id", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "rule_versions_workspace_id_rule_id_id";
DROP INDEX CONCURRENTLY "broadcast_recipients_workspace_id_broadcast_id_id";
DROP INDEX CONCURRENTLY "automation_runs_workspace_id_automation_id_id";
DROP INDEX CONCURRENTLY "onsite_form_versions_workspace_id_onsite_form_id_id";
DROP INDEX CONCURRENTLY "automation_versions_workspace_id_automation_id_id";
DROP INDEX CONCURRENTLY "rule_firings_workspace_id_contact_id_id";
