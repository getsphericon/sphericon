-- +goose Up
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "tracking_withdrawn_at" timestamptz NULL;
-- modify "orders" table
ALTER TABLE "orders" ADD COLUMN "credited_tracking_withdrawn_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "orders" table
ALTER TABLE "orders" DROP COLUMN "credited_tracking_withdrawn_at";
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "tracking_withdrawn_at";
