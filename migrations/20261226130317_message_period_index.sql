-- +goose NO TRANSACTION
-- +goose Up
-- create index "outboundmessage_workspace_id_kind_claimed_at" to table: "outbound_messages"
-- Built before the index it replaces is dropped, and neither blocks a send.
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_kind_claimed_at" ON "outbound_messages" ("workspace_id", "kind", "claimed_at");
-- drop index "outboundmessage_workspace_id_kind_created_at" from table: "outbound_messages"
DROP INDEX CONCURRENTLY "outboundmessage_workspace_id_kind_created_at";

-- +goose Down
-- reverse: drop index "outboundmessage_workspace_id_kind_created_at" from table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_kind_created_at" ON "outbound_messages" ("workspace_id", "kind", "created_at");
-- reverse: create index "outboundmessage_workspace_id_kind_claimed_at" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outboundmessage_workspace_id_kind_claimed_at";
