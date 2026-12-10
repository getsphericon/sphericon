-- +goose NO TRANSACTION
-- +goose Up
-- create index "apitoken_workspace_id_created_at_id" to table: "api_tokens"
CREATE INDEX CONCURRENTLY "apitoken_workspace_id_created_at_id" ON "api_tokens" ("workspace_id", "created_at", "id");
-- create index "automationrun_workspace_id_automation_id_created_at_id" to table: "automation_runs"
CREATE INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_created_at_id" ON "automation_runs" ("workspace_id", "automation_id", "created_at", "id");
-- create index "automationskippedentry_workspace_id_automation_id_created_at_id" to table: "automation_skipped_entries"
CREATE INDEX CONCURRENTLY "automationskippedentry_workspace_id_automation_id_created_at_id" ON "automation_skipped_entries" ("workspace_id", "automation_id", "created_at", "id");
-- create index "automation_workspace_id_created_at_id" to table: "automations"
CREATE INDEX CONCURRENTLY "automation_workspace_id_created_at_id" ON "automations" ("workspace_id", "created_at", "id");
-- create index "broadcast_workspace_id_created_at_id" to table: "broadcasts"
CREATE INDEX CONCURRENTLY "broadcast_workspace_id_created_at_id" ON "broadcasts" ("workspace_id", "created_at", "id");
-- create index "emailtemplate_workspace_id_created_at_id" to table: "email_templates"
CREATE INDEX CONCURRENTLY "emailtemplate_workspace_id_created_at_id" ON "email_templates" ("workspace_id", "created_at", "id");
-- create index "integration_workspace_id_created_at_id" to table: "integrations"
CREATE INDEX CONCURRENTLY "integration_workspace_id_created_at_id" ON "integrations" ("workspace_id", "created_at", "id");
-- create index "rulefiring_workspace_id_rule_id_created_at_id" to table: "rule_firings"
CREATE INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_created_at_id" ON "rule_firings" ("workspace_id", "rule_id", "created_at", "id");
-- create index "rule_workspace_id_created_at_id" to table: "rules"
CREATE INDEX CONCURRENTLY "rule_workspace_id_created_at_id" ON "rules" ("workspace_id", "created_at", "id");
-- create index "segment_workspace_id_created_at_id" to table: "segments"
CREATE INDEX CONCURRENTLY "segment_workspace_id_created_at_id" ON "segments" ("workspace_id", "created_at", "id");
-- create index "sendingdomain_workspace_id_created_at_id" to table: "sending_domains"
CREATE INDEX CONCURRENTLY "sendingdomain_workspace_id_created_at_id" ON "sending_domains" ("workspace_id", "created_at", "id");
-- create index "tag_workspace_id_created_at_id" to table: "tags"
CREATE INDEX CONCURRENTLY "tag_workspace_id_created_at_id" ON "tags" ("workspace_id", "created_at", "id");
-- create index "webhookendpoint_workspace_id_created_at_id" to table: "webhook_endpoints"
CREATE INDEX CONCURRENTLY "webhookendpoint_workspace_id_created_at_id" ON "webhook_endpoints" ("workspace_id", "created_at", "id");

-- +goose Down
-- reverse: create index "webhookendpoint_workspace_id_created_at_id" to table: "webhook_endpoints"
DROP INDEX CONCURRENTLY "webhookendpoint_workspace_id_created_at_id";
-- reverse: create index "tag_workspace_id_created_at_id" to table: "tags"
DROP INDEX CONCURRENTLY "tag_workspace_id_created_at_id";
-- reverse: create index "sendingdomain_workspace_id_created_at_id" to table: "sending_domains"
DROP INDEX CONCURRENTLY "sendingdomain_workspace_id_created_at_id";
-- reverse: create index "segment_workspace_id_created_at_id" to table: "segments"
DROP INDEX CONCURRENTLY "segment_workspace_id_created_at_id";
-- reverse: create index "rule_workspace_id_created_at_id" to table: "rules"
DROP INDEX CONCURRENTLY "rule_workspace_id_created_at_id";
-- reverse: create index "rulefiring_workspace_id_rule_id_created_at_id" to table: "rule_firings"
DROP INDEX CONCURRENTLY "rulefiring_workspace_id_rule_id_created_at_id";
-- reverse: create index "integration_workspace_id_created_at_id" to table: "integrations"
DROP INDEX CONCURRENTLY "integration_workspace_id_created_at_id";
-- reverse: create index "emailtemplate_workspace_id_created_at_id" to table: "email_templates"
DROP INDEX CONCURRENTLY "emailtemplate_workspace_id_created_at_id";
-- reverse: create index "broadcast_workspace_id_created_at_id" to table: "broadcasts"
DROP INDEX CONCURRENTLY "broadcast_workspace_id_created_at_id";
-- reverse: create index "automation_workspace_id_created_at_id" to table: "automations"
DROP INDEX CONCURRENTLY "automation_workspace_id_created_at_id";
-- reverse: create index "automationskippedentry_workspace_id_automation_id_created_at_id" to table: "automation_skipped_entries"
DROP INDEX CONCURRENTLY "automationskippedentry_workspace_id_automation_id_created_at_id";
-- reverse: create index "automationrun_workspace_id_automation_id_created_at_id" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automationrun_workspace_id_automation_id_created_at_id";
-- reverse: create index "apitoken_workspace_id_created_at_id" to table: "api_tokens"
DROP INDEX CONCURRENTLY "apitoken_workspace_id_created_at_id";
