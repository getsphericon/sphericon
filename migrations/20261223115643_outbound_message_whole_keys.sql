-- +goose NO TRANSACTION
-- +goose Up
-- Each whole unique index is built beside the partial one it replaces, so uniqueness holds
-- throughout; the next migration gives it that one's name.
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_whole" ON "outbound_messages" ("workspace_id", "broadcast_recipient_id");
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_whole" ON "outbound_messages" ("workspace_id", "automation_run_id", "automation_step_id");
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_key";
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_key";
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id";
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id";

-- +goose Down
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id" ON "outbound_messages" ("workspace_id", "automation_run_id");
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id" ON "outbound_messages" ("workspace_id", "broadcast_recipient_id");
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_key" ON "outbound_messages" ("workspace_id", "automation_run_id", "automation_step_id") WHERE ((automation_run_id IS NOT NULL) AND (automation_step_id IS NOT NULL));
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_key" ON "outbound_messages" ("workspace_id", "broadcast_recipient_id") WHERE (broadcast_recipient_id IS NOT NULL);
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_whole";
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_whole";
