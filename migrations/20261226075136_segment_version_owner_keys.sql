-- +goose NO TRANSACTION

-- +goose Up
-- create index "segment_versions_workspace_id_id" to table: "segment_versions"
-- The key of the composite foreign key of ad_audiences (ADR 0017), built without blocking writes.
CREATE UNIQUE INDEX CONCURRENTLY "segment_versions_workspace_id_id" ON "segment_versions" ("workspace_id", "id");
-- create index "segment_versions_workspace_id_segment_id_id" to table: "segment_versions"
-- The key of the owner key of ad_audiences (ADR 0250): a version is of the Segment its row names.
CREATE UNIQUE INDEX CONCURRENTLY "segment_versions_workspace_id_segment_id_id" ON "segment_versions" ("workspace_id", "segment_id", "id");

-- +goose Down
-- reverse: create index "segment_versions_workspace_id_segment_id_id" to table: "segment_versions"
DROP INDEX CONCURRENTLY IF EXISTS "segment_versions_workspace_id_segment_id_id";
-- reverse: create index "segment_versions_workspace_id_id" to table: "segment_versions"
DROP INDEX CONCURRENTLY IF EXISTS "segment_versions_workspace_id_id";
