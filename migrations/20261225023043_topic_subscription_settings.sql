-- +goose Up
-- modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" ADD COLUMN "asked_parameters" jsonb NULL, ADD COLUMN "verification_settings_encrypted" character varying NULL, ADD COLUMN "reapply_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" DROP COLUMN "reapply_at", DROP COLUMN "verification_settings_encrypted", DROP COLUMN "asked_parameters";
