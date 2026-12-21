-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "customer_import_mode", DROP COLUMN "customer_import_fields", ADD COLUMN "import_streams" jsonb NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "import_streams", ADD COLUMN "customer_import_fields" jsonb NULL, ADD COLUMN "customer_import_mode" character varying NOT NULL DEFAULT 'disabled';
ALTER TABLE "connections" ALTER COLUMN "customer_import_mode" DROP DEFAULT;
