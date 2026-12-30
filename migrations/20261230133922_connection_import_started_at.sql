-- +goose Up
-- modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" ADD COLUMN "import_started_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" DROP COLUMN "import_started_at";
