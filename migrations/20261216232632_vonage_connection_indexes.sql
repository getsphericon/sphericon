-- +goose NO TRANSACTION

-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY "connections_workspace_id_id" ON "connections" ("workspace_id", "id");
CREATE INDEX CONCURRENTLY "integration_workspace_id_connection_id" ON "integrations" ("workspace_id", "connection_id");

-- +goose Down
DROP INDEX CONCURRENTLY "integration_workspace_id_connection_id";
DROP INDEX CONCURRENTLY "connections_workspace_id_id";
