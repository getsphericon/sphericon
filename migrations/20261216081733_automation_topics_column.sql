-- +goose Up
-- modify "automations" table
ALTER TABLE "automations" ADD COLUMN "topic_id" bigint NULL;

-- +goose Down
-- reverse: modify "automations" table
ALTER TABLE "automations" DROP COLUMN "topic_id";
