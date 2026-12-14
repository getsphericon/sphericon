-- +goose NO TRANSACTION
-- +goose Up
-- create index "automation_versions_workspace_id_automation_id_id" to table: "automation_versions"
CREATE UNIQUE INDEX CONCURRENTLY "automation_versions_workspace_id_automation_id_id" ON "automation_versions" ("workspace_id", "automation_id", "id");
-- create index "rule_versions_workspace_id_rule_id_id" to table: "rule_versions"
CREATE UNIQUE INDEX CONCURRENTLY "rule_versions_workspace_id_rule_id_id" ON "rule_versions" ("workspace_id", "rule_id", "id");
-- create index "automationrun_workspace_id_automation_id_version_id" to table: "automation_runs"
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_version_id" ON "automation_runs" ("workspace_id", "automation_id", "version_id");
-- create index "rulefiring_workspace_id_rule_id_version_id" to table: "rule_firings"
CREATE INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_version_id" ON "rule_firings" ("workspace_id", "rule_id", "version_id");
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD CONSTRAINT "automation_runs_version_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "version_id") REFERENCES "automation_versions" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;
-- modify "rule_firings" table
ALTER TABLE "rule_firings" ADD CONSTRAINT "rule_firings_version_id_owner" FOREIGN KEY ("workspace_id", "rule_id", "version_id") REFERENCES "rule_versions" ("workspace_id", "rule_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;

-- +goose Down
-- reverse: modify "rule_firings" table
ALTER TABLE "rule_firings" DROP CONSTRAINT "rule_firings_version_id_owner";
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP CONSTRAINT "automation_runs_version_id_owner";
-- reverse: create index "rulefiring_workspace_id_rule_id_version_id" to table: "rule_firings"
DROP INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_version_id";
-- reverse: create index "automationrun_workspace_id_automation_id_version_id" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_version_id";
-- reverse: create index "rule_versions_workspace_id_rule_id_id" to table: "rule_versions"
DROP INDEX CONCURRENTLY "rule_versions_workspace_id_rule_id_id";
-- reverse: create index "automation_versions_workspace_id_automation_id_id" to table: "automation_versions"
DROP INDEX CONCURRENTLY "automation_versions_workspace_id_automation_id_id";
