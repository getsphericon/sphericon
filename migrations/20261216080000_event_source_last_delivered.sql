-- +goose Up
-- modify "event_sources" table
ALTER TABLE "event_sources" ADD COLUMN "last_delivered_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "event_sources" table
ALTER TABLE "event_sources" DROP COLUMN "last_delivered_at";
