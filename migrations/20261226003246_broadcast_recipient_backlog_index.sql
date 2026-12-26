-- +goose NO TRANSACTION
-- +goose Up
-- create index "broadcast_recipients_backlog" to table: "broadcast_recipients"
CREATE INDEX CONCURRENTLY "broadcast_recipients_backlog" ON "broadcast_recipients" ("workspace_id", "broadcast_id", "queue_at", "id") WHERE (queue_at IS NOT NULL);

-- +goose Down
-- reverse: create index "broadcast_recipients_backlog" to table: "broadcast_recipients"
DROP INDEX CONCURRENTLY "broadcast_recipients_backlog";
