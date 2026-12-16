-- +goose Up
-- modify "captured_messages" table
ALTER TABLE "captured_messages" ADD COLUMN "topic_id" bigint NULL;
-- modify "consent_stamps" table
ALTER TABLE "consent_stamps" ADD COLUMN "topic_id" bigint NULL;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "topic_id" bigint NULL;
-- modify "unsubscribes" table
ALTER TABLE "unsubscribes" ADD COLUMN "topic_id" bigint NULL;

-- +goose Down
-- reverse: modify "unsubscribes" table
ALTER TABLE "unsubscribes" DROP COLUMN "topic_id";
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "topic_id";
-- reverse: modify "consent_stamps" table
ALTER TABLE "consent_stamps" DROP COLUMN "topic_id";
-- reverse: modify "captured_messages" table
ALTER TABLE "captured_messages" DROP COLUMN "topic_id";
