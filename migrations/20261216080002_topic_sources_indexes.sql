-- +goose NO TRANSACTION
-- +goose Up
-- create index "topics_workspace_id_id" to table: "topics"
CREATE UNIQUE INDEX CONCURRENTLY "topics_workspace_id_id" ON "topics" ("workspace_id", "id");
-- create index "captured_messages_workspace_id_topic_id" to table: "captured_messages"
CREATE INDEX CONCURRENTLY "captured_messages_workspace_id_topic_id" ON "captured_messages" ("workspace_id", "topic_id");
-- create index "consent_stamps_workspace_id_topic_id" to table: "consent_stamps"
CREATE INDEX CONCURRENTLY "consent_stamps_workspace_id_topic_id" ON "consent_stamps" ("workspace_id", "topic_id");
-- create index "outbound_messages_workspace_id_topic_id" to table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outbound_messages_workspace_id_topic_id" ON "outbound_messages" ("workspace_id", "topic_id");
-- create index "unsubscribes_workspace_id_topic_id" to table: "unsubscribes"
CREATE INDEX CONCURRENTLY "unsubscribes_workspace_id_topic_id" ON "unsubscribes" ("workspace_id", "topic_id");
-- create the sources' unique keys with the Topic, under a name of their own until the old keys go (the next migrations)
CREATE UNIQUE INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source_topic" ON "consent_stamps" ("workspace_id", "channel", "destination", "sending_source", "automation_id", "topic_id") NULLS NOT DISTINCT;
CREATE UNIQUE INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source_topic" ON "unsubscribes" ("workspace_id", "channel", "destination", "sending_source", "automation_id", "topic_id") NULLS NOT DISTINCT;

-- +goose Down
-- reverse: the sources' unique keys with the Topic
DROP INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source_topic";
DROP INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source_topic";
-- reverse: create index "unsubscribes_workspace_id_topic_id" to table: "unsubscribes"
DROP INDEX CONCURRENTLY "unsubscribes_workspace_id_topic_id";
-- reverse: create index "outbound_messages_workspace_id_topic_id" to table: "outbound_messages"
DROP INDEX CONCURRENTLY "outbound_messages_workspace_id_topic_id";
-- reverse: create index "consent_stamps_workspace_id_topic_id" to table: "consent_stamps"
DROP INDEX CONCURRENTLY "consent_stamps_workspace_id_topic_id";
-- reverse: create index "captured_messages_workspace_id_topic_id" to table: "captured_messages"
DROP INDEX CONCURRENTLY "captured_messages_workspace_id_topic_id";
-- reverse: create index "topics_workspace_id_id" to table: "topics"
DROP INDEX CONCURRENTLY "topics_workspace_id_id";
