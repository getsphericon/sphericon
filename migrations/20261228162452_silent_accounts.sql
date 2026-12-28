-- +goose Up
-- modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" ADD COLUMN "silence_started_at" timestamptz NULL, ADD COLUMN "silence_heard_at" timestamptz NULL, ADD COLUMN "silence_waiting_until" timestamptz NULL, ADD COLUMN "silence_reported_at" timestamptz NULL, ADD COLUMN "silence_told_at" timestamptz NULL, ADD COLUMN "stop_told_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_provider_state" table
ALTER TABLE "connection_provider_state" DROP COLUMN "stop_told_at", DROP COLUMN "silence_told_at", DROP COLUMN "silence_reported_at", DROP COLUMN "silence_waiting_until", DROP COLUMN "silence_heard_at", DROP COLUMN "silence_started_at";
