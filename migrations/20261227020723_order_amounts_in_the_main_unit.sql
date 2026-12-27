-- +goose Up
-- modify "order_facts" table
ALTER TABLE "order_facts" ADD COLUMN "total" numeric NULL;
-- modify "order_movements" table
ALTER TABLE "order_movements" ALTER COLUMN "amount" DROP NOT NULL, ADD COLUMN "change" numeric NOT NULL DEFAULT 0;

-- +goose Down
-- reverse: modify "order_movements" table
ALTER TABLE "order_movements" DROP COLUMN "change", ALTER COLUMN "amount" SET NOT NULL;
-- reverse: modify "order_facts" table
ALTER TABLE "order_facts" DROP COLUMN "total";
