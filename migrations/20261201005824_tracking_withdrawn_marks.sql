-- +goose Up
-- modify "orders" table
ALTER TABLE "orders" ADD COLUMN "credited_tracking_withdrawn_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "orders" table
ALTER TABLE "orders" DROP COLUMN "credited_tracking_withdrawn_at";
