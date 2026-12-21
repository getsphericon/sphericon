-- +goose Up
-- Add the ordered results and the Identify context used by pending operations.
ALTER TABLE "store_order_events" ADD COLUMN "operations" jsonb NULL, ADD COLUMN "identified_contact" bigint NULL;

-- +goose Down
ALTER TABLE "store_order_events" DROP COLUMN "identified_contact", DROP COLUMN "operations";
