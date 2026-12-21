-- +goose NO TRANSACTION
-- +goose Up
-- create index "storeorderevent_updated_at" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_updated_at" ON "store_order_events" ("updated_at") WHERE (processing_state IN ('applied', 'invalid', 'discarded') OR (processing_state = 'conflict' AND conflict_acknowledged_at IS NOT NULL));
-- create index "storeorderevent_workspace_id_connection_id" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_workspace_id_connection_id" ON "store_order_events" ("workspace_id", "connection_id") WHERE (((processing_state)::text = 'failed'::text) OR (((processing_state)::text = 'conflict'::text) AND (conflict_acknowledged_at IS NULL)));

-- +goose Down
-- reverse: create index "storeorderevent_workspace_id_connection_id" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_workspace_id_connection_id";
-- reverse: create index "storeorderevent_updated_at" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_updated_at";
