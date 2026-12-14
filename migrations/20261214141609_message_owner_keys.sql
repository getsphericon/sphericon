-- +goose NO TRANSACTION
-- +goose Up
-- create index "automation_runs_workspace_id_automation_id_id" to table: "automation_runs"
CREATE UNIQUE INDEX CONCURRENTLY "automation_runs_workspace_id_automation_id_id" ON "automation_runs" ("workspace_id", "automation_id", "id");
-- create index "broadcast_recipients_workspace_id_broadcast_id_id" to table: "broadcast_recipients"
CREATE UNIQUE INDEX CONCURRENTLY "broadcast_recipients_workspace_id_broadcast_id_id" ON "broadcast_recipients" ("workspace_id", "broadcast_id", "id");
-- create index "outbound_messages_workspace_id_automation_id_run" to table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_id_run" ON "outbound_messages" ("workspace_id", "automation_id", "automation_run_id");
-- create index "outbound_messages_workspace_id_broadcast_id_recipient" to table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_id_recipient" ON "outbound_messages" ("workspace_id", "broadcast_id", "broadcast_recipient_id");
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD CONSTRAINT "outbound_messages_automation_run_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID, ADD CONSTRAINT "outbound_messages_broadcast_recipient_id_owner" FOREIGN KEY ("workspace_id", "broadcast_id", "broadcast_recipient_id") REFERENCES "broadcast_recipients" ("workspace_id", "broadcast_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (broadcast_recipient_id) NOT VALID;
-- drop index "outbound_messages_workspace_id_automation_id" from table: "outbound_messages" (the new index leads with the same columns)
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_id";

-- +goose Down
-- reverse: drop index "outbound_messages_workspace_id_automation_id" from table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_id" ON "outbound_messages" ("workspace_id", "automation_id");
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_broadcast_recipient_id_owner", DROP CONSTRAINT "outbound_messages_automation_run_id_owner";
-- reverse: create index "outbound_messages_workspace_id_broadcast_id_recipient" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_broadcast_id_recipient";
-- reverse: create index "outbound_messages_workspace_id_automation_id_run" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_automation_id_run";
-- reverse: create index "broadcast_recipients_workspace_id_broadcast_id_id" to table: "broadcast_recipients"
DROP INDEX CONCURRENTLY "broadcast_recipients_workspace_id_broadcast_id_id";
-- reverse: create index "automation_runs_workspace_id_automation_id_id" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automation_runs_workspace_id_automation_id_id";
