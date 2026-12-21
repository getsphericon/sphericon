-- +goose NO TRANSACTION
-- +goose Up
-- create index "storeorderevent_workspace_id_identified_contact" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_workspace_id_identified_contact" ON "store_order_events" ("workspace_id", "identified_contact");

-- +goose Down
-- reverse: create index "storeorderevent_workspace_id_identified_contact" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_workspace_id_identified_contact";
