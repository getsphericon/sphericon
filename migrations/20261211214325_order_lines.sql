-- +goose Up
-- modify "order_facts" table
ALTER TABLE "order_facts" ADD COLUMN "lines" jsonb NULL;
-- modify "orders" table
ALTER TABLE "orders" ADD COLUMN "lines" jsonb NULL;

-- +goose Down
-- reverse: modify "orders" table
ALTER TABLE "orders" DROP COLUMN "lines";
-- reverse: modify "order_facts" table
ALTER TABLE "order_facts" DROP COLUMN "lines";
