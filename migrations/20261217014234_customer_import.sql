-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "customer_import_mode" character varying NOT NULL DEFAULT 'disabled', ADD COLUMN "customer_import_fields" jsonb NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "customer_import_fields", DROP COLUMN "customer_import_mode";
