-- +goose NO TRANSACTION
-- +goose Up
-- create index "event_workspace_id_written_xid_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_written_xid_id" ON "events" ("workspace_id", "written_xid", "id");
-- create index "ordermovement_workspace_id_written_xid_id" to table: "order_movements"
CREATE INDEX CONCURRENTLY "ordermovement_workspace_id_written_xid_id" ON "order_movements" ("workspace_id", "written_xid", "id");
-- create index "order_workspace_id_written_xid_id" to table: "orders"
CREATE INDEX CONCURRENTLY "order_workspace_id_written_xid_id" ON "orders" ("workspace_id", "written_xid", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "event_workspace_id_written_xid_id";
DROP INDEX CONCURRENTLY "ordermovement_workspace_id_written_xid_id";
DROP INDEX CONCURRENTLY "order_workspace_id_written_xid_id";
