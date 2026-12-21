-- +goose NO TRANSACTION
-- +goose Up
-- create index "segment_versions_by_workspace_number" to table: "segment_versions"
CREATE UNIQUE INDEX CONCURRENTLY "segment_versions_by_workspace_number" ON "segment_versions" ("workspace_id", "segment_id", "number");
-- create index "onsiteformversion_workspace_id_segment_id" to table: "onsite_form_versions"
CREATE INDEX CONCURRENTLY "onsiteformversion_workspace_id_segment_id" ON "onsite_form_versions" ("workspace_id", "segment_id");

-- +goose Down
-- reverse: create index "onsiteformversion_workspace_id_segment_id" to table: "onsite_form_versions"
DROP INDEX CONCURRENTLY "onsiteformversion_workspace_id_segment_id";
-- reverse: create index "segment_versions_by_workspace_number" to table: "segment_versions"
DROP INDEX CONCURRENTLY "segment_versions_by_workspace_number";
