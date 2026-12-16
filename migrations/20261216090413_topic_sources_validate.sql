-- +goose NO TRANSACTION
-- +goose Up
-- validate the Topic keys the previous migration added NOT VALID
ALTER TABLE "captured_messages" VALIDATE CONSTRAINT "captured_messages_topics_topic";
ALTER TABLE "consent_stamps" VALIDATE CONSTRAINT "consent_stamps_topics_topic";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_topics_topic";
ALTER TABLE "unsubscribes" VALIDATE CONSTRAINT "unsubscribes_topics_topic";
-- drop index "consent_stamps_ws_channel_dest_source" from table: "consent_stamps" (the next migration gives the key with the Topic its name)
DROP INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source";
-- drop index "unsubscribes_ws_channel_dest_source" from table: "unsubscribes" (the next migration gives the key with the Topic its name)
DROP INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source";

-- +goose Down
-- reverse: the sources' unique keys without the Topic
CREATE UNIQUE INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source" ON "unsubscribes" ("workspace_id", "channel", "destination", "sending_source", "automation_id") NULLS NOT DISTINCT;
CREATE UNIQUE INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source" ON "consent_stamps" ("workspace_id", "channel", "destination", "sending_source", "automation_id") NULLS NOT DISTINCT;
-- validation has no reverse
