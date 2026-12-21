-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "last_order_conflict_at";
-- modify "store_order_events" table
ALTER TABLE "store_order_events" ADD COLUMN "conflict_acknowledged_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "conflict_acknowledged_at";
-- reverse: modify "connections" table
ALTER TABLE "connections" ADD COLUMN "last_order_conflict_at" timestamptz NULL;
