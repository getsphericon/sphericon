-- +goose Up
ALTER TABLE "held_order_events" ADD COLUMN "origin_key" character varying NOT NULL DEFAULT '';
ALTER TABLE "orders" ADD COLUMN "origin_key" character varying NOT NULL DEFAULT '';
ALTER TABLE "workspaces" ADD COLUMN "authoritative_order_feeds" jsonb NULL;

-- +goose Down
ALTER TABLE "workspaces" DROP COLUMN "authoritative_order_feeds";
ALTER TABLE "orders" DROP COLUMN "origin_key";
ALTER TABLE "held_order_events" DROP COLUMN "origin_key";
