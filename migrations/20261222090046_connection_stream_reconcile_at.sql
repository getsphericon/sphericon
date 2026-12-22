-- +goose Up
-- modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" ADD COLUMN "reconcile_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" DROP COLUMN "reconcile_at";
