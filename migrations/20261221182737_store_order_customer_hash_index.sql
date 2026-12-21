-- +goose NO TRANSACTION
-- +goose Up
-- create index "storeorderevent_workspace_id_customer_email_hash" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_workspace_id_customer_email_hash" ON "store_order_events" ("workspace_id", "customer_email_hash") WHERE (customer_email_hash IS NOT NULL);

-- +goose Down
-- reverse: create index "storeorderevent_workspace_id_customer_email_hash" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_workspace_id_customer_email_hash";
