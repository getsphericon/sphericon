-- +goose NO TRANSACTION

-- +goose Up
-- create index "segment_versions_workspace_id_id" to table: "segment_versions"
-- The key of the composite foreign key of ad_audiences (ADR 0017), built without blocking writes.
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS "segment_versions_workspace_id_id" ON "segment_versions" ("workspace_id", "id");

-- +goose Down
-- reverse: create index "segment_versions_workspace_id_id" to table: "segment_versions"
DROP INDEX CONCURRENTLY IF EXISTS "segment_versions_workspace_id_id";
