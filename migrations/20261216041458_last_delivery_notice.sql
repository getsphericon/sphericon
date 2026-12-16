-- +goose Up
-- modify "integration_provider_state" table
ALTER TABLE "integration_provider_state" ADD COLUMN "last_delivery_notice_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "integration_provider_state" table
ALTER TABLE "integration_provider_state" DROP COLUMN "last_delivery_notice_at";
