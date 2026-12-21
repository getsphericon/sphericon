-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "reception_key" character varying NULL, ADD COLUMN "reception_verification_encrypted" character varying NULL;
-- modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "normalized_order", ADD COLUMN "normalized_delivery" bytea NULL;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP COLUMN "normalized_delivery", ADD COLUMN "normalized_order" bytea NULL;
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "reception_verification_encrypted", DROP COLUMN "reception_key";
