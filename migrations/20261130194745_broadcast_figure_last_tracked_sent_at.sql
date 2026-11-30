-- +goose Up
-- modify "broadcast_figures" table
ALTER TABLE "broadcast_figures" ADD COLUMN "last_tracked_sent_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "broadcast_figures" table
ALTER TABLE "broadcast_figures" DROP COLUMN "last_tracked_sent_at";
