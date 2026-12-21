-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "order_subscription_url", DROP COLUMN "order_subscription_state", DROP COLUMN "order_subscription_since";

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" ADD COLUMN "order_subscription_since" timestamptz NULL, ADD COLUMN "order_subscription_state" character varying NOT NULL, ADD COLUMN "order_subscription_url" character varying NULL;
