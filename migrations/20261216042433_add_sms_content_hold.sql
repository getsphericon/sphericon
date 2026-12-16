-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "content_held_at" timestamptz NULL, ADD COLUMN "content_accepted_at" timestamptz NULL;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "content_refused_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "content_refused_at";
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "content_accepted_at", DROP COLUMN "content_held_at";
