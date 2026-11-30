-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "sending_started_at" timestamptz NULL;
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "broadcast_tracking_excluded" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "broadcast_tracking_excluded";
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "sending_started_at";
