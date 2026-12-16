-- +goose Up
-- modify "captured_messages" table
ALTER TABLE "captured_messages" ADD CONSTRAINT "captured_messages_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "consent_stamps" table
ALTER TABLE "consent_stamps" ADD CONSTRAINT "consent_stamps_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD CONSTRAINT "outbound_messages_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "unsubscribes" table
ALTER TABLE "unsubscribes" ADD CONSTRAINT "unsubscribes_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "unsubscribes" table
ALTER TABLE "unsubscribes" DROP CONSTRAINT "unsubscribes_topics_topic";
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_topics_topic";
-- reverse: modify "consent_stamps" table
ALTER TABLE "consent_stamps" DROP CONSTRAINT "consent_stamps_topics_topic";
-- reverse: modify "captured_messages" table
ALTER TABLE "captured_messages" DROP CONSTRAINT "captured_messages_topics_topic";
