-- +goose NO TRANSACTION
-- +goose Up
-- create index "outbound_messages_workspace_id_automation_run_id_step_key" to table: "outbound_messages"
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_key" ON "outbound_messages" ("workspace_id", "automation_run_id", "automation_step_id") WHERE ((automation_run_id IS NOT NULL) AND (automation_step_id IS NOT NULL));
-- create index "outbound_messages_workspace_id_broadcast_recipient_id_key" to table: "outbound_messages"
CREATE UNIQUE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_key" ON "outbound_messages" ("workspace_id", "broadcast_recipient_id") WHERE (broadcast_recipient_id IS NOT NULL);

-- +goose Down
-- reverse: create index "outbound_messages_workspace_id_broadcast_recipient_id_key" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_recipient_id_key";
-- reverse: create index "outbound_messages_workspace_id_automation_run_id_step_key" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_run_id_step_key";
