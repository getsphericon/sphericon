-- +goose Up
-- Both tables came with 20261229223150, and no release has written a row to them: neither column has a
-- value to give an earlier row, and a default would say something of a feed that nobody did.
-- modify "warehouse_feed_tables" table
-- squawk-ignore adding-required-field
ALTER TABLE "warehouse_feed_tables" ADD COLUMN "removals_read_at" timestamptz NOT NULL, ADD COLUMN "load_asked_at" timestamptz NULL;
-- modify "warehouse_feeds" table
-- squawk-ignore adding-required-field
ALTER TABLE "warehouse_feeds" ADD COLUMN "feed_state" character varying NOT NULL;

-- +goose Down
-- reverse: modify "warehouse_feeds" table
ALTER TABLE "warehouse_feeds" DROP COLUMN "feed_state";
-- reverse: modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" DROP COLUMN "load_asked_at", DROP COLUMN "removals_read_at";
