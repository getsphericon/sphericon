-- +goose NO TRANSACTION
-- +goose Up
-- create index "broadcasts_workspace_id_topic_id" to table: "broadcasts"
CREATE INDEX CONCURRENTLY "broadcasts_workspace_id_topic_id" ON "broadcasts" ("workspace_id", "topic_id");

-- +goose Down
-- reverse: create index "broadcasts_workspace_id_topic_id" to table: "broadcasts"
DROP INDEX CONCURRENTLY "broadcasts_workspace_id_topic_id";
