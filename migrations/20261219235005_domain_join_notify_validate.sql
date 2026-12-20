-- +goose NO TRANSACTION
-- +goose Up
-- create index "workspace_domain_join_opener_id" to table: "workspaces"
CREATE INDEX CONCURRENTLY "workspace_domain_join_opener_id" ON "workspaces" ("domain_join_opener_id");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "workspaces" VALIDATE CONSTRAINT "workspaces_memberships_domain_join_opener";

-- +goose Down
-- reverse: create index "workspace_domain_join_opener_id" to table: "workspaces"
DROP INDEX CONCURRENTLY "workspace_domain_join_opener_id";
-- validation has no reverse
SELECT 1;
