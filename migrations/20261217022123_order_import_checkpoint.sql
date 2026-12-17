-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "order_import_before" timestamptz NULL, ADD COLUMN "order_import_cursor" character varying NULL, ADD COLUMN "order_import_processed" bigint NOT NULL DEFAULT 0;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "order_import_processed", DROP COLUMN "order_import_cursor", DROP COLUMN "order_import_before";
