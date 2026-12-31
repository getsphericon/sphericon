-- +goose Up
-- modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" ADD COLUMN "columns_gained" bigint NOT NULL DEFAULT 0;

-- +goose Down
-- reverse: modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" DROP COLUMN "columns_gained";
