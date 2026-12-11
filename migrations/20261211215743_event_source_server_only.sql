-- +goose Up
-- modify "event_sources" table
ALTER TABLE "event_sources" ADD COLUMN "server_only" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "event_sources" table
ALTER TABLE "event_sources" DROP COLUMN "server_only";
