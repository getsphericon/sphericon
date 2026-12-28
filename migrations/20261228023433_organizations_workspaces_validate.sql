-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "workspace_organization_id" to table: "workspaces"
DROP INDEX CONCURRENTLY IF EXISTS "workspace_organization_id";
CREATE INDEX CONCURRENTLY "workspace_organization_id" ON "workspaces" ("organization_id");
ALTER TABLE "workspaces" VALIDATE CONSTRAINT "workspaces_organizations_workspaces";

-- +goose Down
-- A validated key stays valid: the down of the migration before drops it.
DROP INDEX CONCURRENTLY IF EXISTS "workspace_organization_id";
