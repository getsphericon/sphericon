-- +goose Up
-- The table came with 20261229223150, and no release has written a row to it, so no earlier row needs a value.
-- modify "warehouse_feed_tables" table
-- squawk-ignore adding-required-field
ALTER TABLE "warehouse_feed_tables" ADD COLUMN "history_xid" xid8 NOT NULL, ADD COLUMN "cluster" bigint NOT NULL, ADD COLUMN "start_over_reason" character varying NULL, ADD COLUMN "reload" character varying NULL;

-- +goose Down
-- reverse: modify "warehouse_feed_tables" table
ALTER TABLE "warehouse_feed_tables" DROP COLUMN "reload", DROP COLUMN "start_over_reason", DROP COLUMN "cluster", DROP COLUMN "history_xid";
