-- +goose NO TRANSACTION
-- +goose Up
-- create index "automations_workspace_id_topic_id" to table: "automations"
CREATE INDEX CONCURRENTLY "automations_workspace_id_topic_id" ON "automations" ("workspace_id", "topic_id");

-- +goose Down
-- reverse: create index "automations_workspace_id_topic_id" to table: "automations"
DROP INDEX CONCURRENTLY "automations_workspace_id_topic_id";
