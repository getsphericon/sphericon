-- +goose Up
-- modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" ADD COLUMN "queue_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" DROP COLUMN "queue_at";
