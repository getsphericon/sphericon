-- +goose NO TRANSACTION
-- +goose Up
-- create index "onsite_form_versions_workspace_id_id" to table: "onsite_form_versions"
CREATE UNIQUE INDEX CONCURRENTLY "onsite_form_versions_workspace_id_id" ON "onsite_form_versions" ("workspace_id", "id");
-- create index "onsite_form_versions_workspace_id_onsite_form_id_id" to table: "onsite_form_versions"
CREATE UNIQUE INDEX CONCURRENTLY "onsite_form_versions_workspace_id_onsite_form_id_id" ON "onsite_form_versions" ("workspace_id", "onsite_form_id", "id");

-- +goose Down
-- reverse: create index "onsite_form_versions_workspace_id_onsite_form_id_id" to table: "onsite_form_versions"
DROP INDEX CONCURRENTLY "onsite_form_versions_workspace_id_onsite_form_id_id";
-- reverse: create index "onsite_form_versions_workspace_id_id" to table: "onsite_form_versions"
DROP INDEX CONCURRENTLY "onsite_form_versions_workspace_id_id";
