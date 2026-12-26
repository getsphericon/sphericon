-- +goose Up
-- modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" ADD COLUMN "queue_at" timestamptz NULL;
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "paced_at" timestamptz NULL, ADD COLUMN "paced_calls" bigint NULL;

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "paced_calls", DROP COLUMN "paced_at";
-- reverse: modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" DROP COLUMN "queue_at";
