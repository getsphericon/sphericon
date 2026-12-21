-- +goose Up
-- modify "store_order_events" table
ALTER TABLE "store_order_events" ADD COLUMN "customer_email_hash" character varying NULL;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "customer_email_hash";
