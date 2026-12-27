-- +goose Up
-- modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" ADD COLUMN "account_callback_registered" boolean NULL;

-- +goose Down
-- reverse: modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" DROP COLUMN "account_callback_registered";
