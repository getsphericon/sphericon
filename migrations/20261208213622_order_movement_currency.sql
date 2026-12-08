-- +goose Up
-- modify "order_movements" table
ALTER TABLE "order_movements" ADD COLUMN "currency" character varying NOT NULL;

-- +goose Down
-- reverse: modify "order_movements" table
ALTER TABLE "order_movements" DROP COLUMN "currency";
