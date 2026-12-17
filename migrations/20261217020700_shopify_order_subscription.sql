-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "order_subscription_url" character varying NULL, ADD COLUMN "order_subscription_active" boolean NOT NULL DEFAULT false, ADD COLUMN "last_order_conflict_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "last_order_conflict_at", DROP COLUMN "order_subscription_active", DROP COLUMN "order_subscription_url";
