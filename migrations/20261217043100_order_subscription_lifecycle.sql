-- +goose Up
ALTER TABLE "connections"
  ALTER COLUMN "customer_import_mode" DROP DEFAULT,
  ADD COLUMN "order_subscription_state" character varying NOT NULL DEFAULT 'inactive',
  ADD COLUMN "order_subscription_since" timestamptz NULL;

UPDATE "connections"
SET "order_subscription_state" = CASE
  WHEN "order_subscription_active" THEN 'active'
  ELSE 'registering'
END, "order_subscription_since" = date_trunc('second', "updated_at")
WHERE "order_subscription_url" IS NOT NULL;

ALTER TABLE "connections"
  ALTER COLUMN "order_subscription_state" DROP DEFAULT,
  DROP COLUMN "order_subscription_active";

-- +goose Down
ALTER TABLE "connections" ADD COLUMN "order_subscription_active" boolean NOT NULL DEFAULT false;
UPDATE "connections" SET "order_subscription_active" = ("order_subscription_state" = 'active');
ALTER TABLE "connections"
  DROP COLUMN "order_subscription_since",
  DROP COLUMN "order_subscription_state",
  ALTER COLUMN "customer_import_mode" SET DEFAULT 'disabled';
