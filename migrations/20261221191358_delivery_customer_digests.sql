-- +goose NO TRANSACTION
-- +goose Up
-- modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "customer_email_hash", ADD COLUMN "customer_email_hashes" jsonb NULL;
-- create index "storeorderevent_customer_email_hashes" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_customer_email_hashes" ON "store_order_events" USING gin ("customer_email_hashes") WHERE (customer_email_hashes IS NOT NULL);

-- +goose Down
-- reverse: create index "storeorderevent_customer_email_hashes" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_customer_email_hashes";
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "customer_email_hashes", ADD COLUMN "customer_email_hash" character varying NULL;
CREATE INDEX CONCURRENTLY "storeorderevent_workspace_id_customer_email_hash" ON "store_order_events" ("workspace_id", "customer_email_hash") WHERE (customer_email_hash IS NOT NULL);
