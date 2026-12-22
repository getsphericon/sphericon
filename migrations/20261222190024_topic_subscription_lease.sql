-- +goose Up
-- modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" ADD COLUMN "lease_ends_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" DROP COLUMN "lease_ends_at";
