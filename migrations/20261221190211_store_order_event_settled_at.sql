-- +goose Up
-- modify "store_order_events" table
ALTER TABLE "store_order_events" ADD COLUMN "settled_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "settled_at";
