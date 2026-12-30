-- +goose NO TRANSACTION

-- +goose Up
-- create index "broadcast_recipients_workspace_id_broadcast_id_variant_id" to table: "broadcast_recipients"
CREATE INDEX CONCURRENTLY "broadcast_recipients_workspace_id_broadcast_id_variant_id" ON "broadcast_recipients" ("workspace_id", "broadcast_id", "variant_id");

-- +goose Down
-- reverse: create index "broadcast_recipients_workspace_id_broadcast_id_variant_id" to table: "broadcast_recipients"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_recipients_workspace_id_broadcast_id_variant_id";
