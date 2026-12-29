-- +goose Up
-- modify "webhook_endpoint_health" table
ALTER TABLE "webhook_endpoint_health" ADD COLUMN "paused_until" timestamptz NULL, ADD COLUMN "paused_status" bigint NULL;

-- +goose Down
-- reverse: modify "webhook_endpoint_health" table
ALTER TABLE "webhook_endpoint_health" DROP COLUMN "paused_status", DROP COLUMN "paused_until";
