-- +goose NO TRANSACTION
-- +goose Up
-- One live version and one draft per Automation and per Rule, kept by the database (ADR 0065), and
-- the lookups of a Trigger built over the live versions only. Each new index is built before the old
-- one goes. A failed concurrent build leaves an invalid index: drop it before a retry.
-- create index "automation_versions_one_live" to table: "automation_versions"
CREATE UNIQUE INDEX CONCURRENTLY "automation_versions_one_live" ON "automation_versions" ("workspace_id", "automation_id") WHERE ((publication_state)::text = 'live'::text);
-- create index "automation_versions_one_draft" to table: "automation_versions"
CREATE UNIQUE INDEX CONCURRENTLY "automation_versions_one_draft" ON "automation_versions" ("workspace_id", "automation_id") WHERE ((publication_state)::text = 'draft'::text);
-- create index "rule_versions_one_live" to table: "rule_versions"
CREATE UNIQUE INDEX CONCURRENTLY "rule_versions_one_live" ON "rule_versions" ("workspace_id", "rule_id") WHERE ((publication_state)::text = 'live'::text);
-- create index "rule_versions_one_draft" to table: "rule_versions"
CREATE UNIQUE INDEX CONCURRENTLY "rule_versions_one_draft" ON "rule_versions" ("workspace_id", "rule_id") WHERE ((publication_state)::text = 'draft'::text);
-- create index "automation_versions_live_trigger_action" to table: "automation_versions"
CREATE INDEX CONCURRENTLY "automation_versions_live_trigger_action" ON "automation_versions" ("workspace_id", "trigger_action") WHERE ((publication_state)::text = 'live'::text);
-- drop index "automationversion_workspace_id_trigger_action" from table: "automation_versions"
DROP INDEX CONCURRENTLY "automationversion_workspace_id_trigger_action";
-- drop index "automation_versions_date_trigger" from table: "automation_versions", then build it over the live versions
DROP INDEX CONCURRENTLY "automation_versions_date_trigger";
-- create index "automation_versions_date_trigger" to table: "automation_versions"
CREATE INDEX CONCURRENTLY "automation_versions_date_trigger" ON "automation_versions" ("workspace_id", "automation_id") WHERE (((publication_state)::text = 'live'::text) AND (trigger_date IS NOT NULL));

-- +goose Down
DROP INDEX CONCURRENTLY "automation_versions_date_trigger";
CREATE INDEX CONCURRENTLY "automation_versions_date_trigger" ON "automation_versions" ("workspace_id", "automation_id") WHERE (trigger_date IS NOT NULL);
CREATE INDEX CONCURRENTLY "automationversion_workspace_id_trigger_action" ON "automation_versions" ("workspace_id", "trigger_action");
DROP INDEX CONCURRENTLY "automation_versions_live_trigger_action";
DROP INDEX CONCURRENTLY "rule_versions_one_draft";
DROP INDEX CONCURRENTLY "rule_versions_one_live";
DROP INDEX CONCURRENTLY "automation_versions_one_draft";
DROP INDEX CONCURRENTLY "automation_versions_one_live";
