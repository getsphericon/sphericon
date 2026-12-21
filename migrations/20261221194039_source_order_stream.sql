-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "order_import_before", DROP COLUMN "order_import_cursor", DROP COLUMN "order_import_processed";

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" ADD COLUMN "order_import_processed" bigint NOT NULL DEFAULT 0, ADD COLUMN "order_import_cursor" character varying NULL, ADD COLUMN "order_import_before" timestamptz NULL;
