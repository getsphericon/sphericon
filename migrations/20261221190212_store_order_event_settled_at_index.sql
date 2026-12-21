-- +goose NO TRANSACTION
-- +goose Up
-- create index "storeorderevent_settled_at" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_settled_at" ON "store_order_events" ("settled_at") WHERE (settled_at IS NOT NULL);
-- drop index "storeorderevent_updated_at" from table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_updated_at";

-- +goose Down
-- reverse: drop index "storeorderevent_updated_at" from table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_updated_at" ON "store_order_events" ("updated_at") WHERE (((processing_state)::text = ANY ((ARRAY['applied'::character varying, 'invalid'::character varying, 'discarded'::character varying])::text[])) OR (((processing_state)::text = 'conflict'::text) AND (conflict_acknowledged_at IS NOT NULL)));
-- reverse: create index "storeorderevent_settled_at" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_settled_at";
