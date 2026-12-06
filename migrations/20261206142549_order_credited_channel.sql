-- +goose Up
-- modify "orders" table
ALTER TABLE "orders" ADD COLUMN "credited_channel" character varying NULL;

-- +goose Down
-- reverse: modify "orders" table
ALTER TABLE "orders" DROP COLUMN "credited_channel";
