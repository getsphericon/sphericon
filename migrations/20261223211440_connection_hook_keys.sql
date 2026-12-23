-- +goose Up
-- The key of a subscription's address was sealed, so no statement can read it: the subscriptions go, and
-- a Member turns each topic on again, which registers the new address with the service.
DELETE FROM "connection_topic_subscriptions";
ALTER TABLE "connection_topic_subscriptions" DROP COLUMN "callback_encrypted", ADD COLUMN "callback_key" character varying NOT NULL, ADD COLUMN "callback_url" character varying NOT NULL;

-- +goose Down
DELETE FROM "connection_topic_subscriptions";
ALTER TABLE "connection_topic_subscriptions" DROP COLUMN "callback_url", DROP COLUMN "callback_key", ADD COLUMN "callback_encrypted" character varying NOT NULL;
