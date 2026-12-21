-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "provider_account_id" character varying NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "provider_account_id";
