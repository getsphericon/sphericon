-- +goose Up
-- modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" ADD COLUMN "settings_fault" character varying NULL, ADD COLUMN "settings_stopped_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" DROP COLUMN "settings_stopped_at", DROP COLUMN "settings_fault";
