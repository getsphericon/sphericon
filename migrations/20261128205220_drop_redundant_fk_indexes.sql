-- +goose NO TRANSACTION
-- +goose Up
-- Drops the single-column indexes of foreign keys that are composite now (ADR 0017): each key's
-- lookup filters on (workspace_id, x_id), which an index leading with both already serves.
-- drop index "automation_runs_contact_id" from table: "automation_runs"
DROP INDEX CONCURRENTLY "automation_runs_contact_id";
-- drop index "automationversion_automation_id" from table: "automation_versions"
DROP INDEX CONCURRENTLY "automationversion_automation_id";
-- drop index "event_contact_id" from table: "events"
DROP INDEX CONCURRENTLY "event_contact_id";
-- drop index "outbound_messages_broadcast_id" from table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_broadcast_id";
-- drop index "outbound_messages_integration_id" from table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_integration_id";
-- drop index "ruleversion_rule_id" from table: "rule_versions"
DROP INDEX CONCURRENTLY "ruleversion_rule_id";
-- drop index "suppressions_contact_id" from table: "suppressions"
DROP INDEX CONCURRENTLY "suppressions_contact_id";

-- +goose Down
-- reverse: drop index "suppressions_contact_id" from table: "suppressions"
CREATE INDEX CONCURRENTLY "suppressions_contact_id" ON "suppressions" ("contact_id");
-- reverse: drop index "ruleversion_rule_id" from table: "rule_versions"
CREATE INDEX CONCURRENTLY "ruleversion_rule_id" ON "rule_versions" ("rule_id");
-- reverse: drop index "outbound_messages_integration_id" from table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_integration_id" ON "outbound_messages" ("integration_id");
-- reverse: drop index "outbound_messages_broadcast_id" from table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_broadcast_id" ON "outbound_messages" ("broadcast_id");
-- reverse: drop index "event_contact_id" from table: "events"
CREATE INDEX CONCURRENTLY "event_contact_id" ON "events" ("contact_id");
-- reverse: drop index "automationversion_automation_id" from table: "automation_versions"
CREATE INDEX CONCURRENTLY "automationversion_automation_id" ON "automation_versions" ("automation_id");
-- reverse: drop index "automation_runs_contact_id" from table: "automation_runs"
CREATE INDEX CONCURRENTLY "automation_runs_contact_id" ON "automation_runs" ("contact_id");
