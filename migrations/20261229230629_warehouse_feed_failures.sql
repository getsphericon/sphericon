-- +goose Up
-- modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" ADD COLUMN "failures" bigint NOT NULL DEFAULT 0, ADD COLUMN "failing_since" timestamptz NULL, ADD COLUMN "stopped_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" DROP COLUMN "stopped_at", DROP COLUMN "failing_since", DROP COLUMN "failures";
