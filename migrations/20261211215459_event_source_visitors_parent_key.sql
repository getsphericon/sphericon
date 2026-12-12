-- +goose NO TRANSACTION
-- +goose Up
-- A Visitor may belong to an Event source (ADR 0236). Its composite foreign key (ADR 0017) needs the
-- Event source's (workspace, id) key first.
-- create index "event_sources_workspace_id_id" to table: "event_sources"
CREATE UNIQUE INDEX CONCURRENTLY "event_sources_workspace_id_id" ON "event_sources" ("workspace_id", "id");

-- +goose Down
DROP INDEX CONCURRENTLY "event_sources_workspace_id_id";
