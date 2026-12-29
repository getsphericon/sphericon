-- +goose Up
-- modify "webhook_deliveries" table
ALTER TABLE "webhook_deliveries" ADD COLUMN "wait_state" character varying NULL;

-- +goose Down
-- reverse: modify "webhook_deliveries" table
ALTER TABLE "webhook_deliveries" DROP COLUMN "wait_state";
