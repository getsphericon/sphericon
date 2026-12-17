-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "heldorderevent_workspace_id_origin_key_order_id" ON "held_order_events" ("workspace_id", "origin_key", "order_id");
CREATE UNIQUE INDEX CONCURRENTLY "order_workspace_id_origin_key_order_id" ON "orders" ("workspace_id", "origin_key", "order_id");
DROP INDEX CONCURRENTLY "heldorderevent_workspace_id_order_id";
DROP INDEX CONCURRENTLY "order_workspace_id_order_id";

-- +goose Down
CREATE UNIQUE INDEX CONCURRENTLY "order_workspace_id_order_id" ON "orders" ("workspace_id", "order_id");
CREATE INDEX CONCURRENTLY "heldorderevent_workspace_id_order_id" ON "held_order_events" ("workspace_id", "order_id");
DROP INDEX CONCURRENTLY "order_workspace_id_origin_key_order_id";
DROP INDEX CONCURRENTLY "heldorderevent_workspace_id_origin_key_order_id";
