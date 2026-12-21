-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "topic_subscriptions_encrypted" character varying NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "topic_subscriptions_encrypted";
