-- +goose NO TRANSACTION
-- +goose Up
-- create index "workspace_consent_stated_by" to table: "workspaces"
CREATE INDEX CONCURRENTLY "workspace_consent_stated_by" ON "workspaces" ("consent_stated_by");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "workspaces" VALIDATE CONSTRAINT "workspaces_users_consent_stater";

-- +goose Down
-- validation has no reverse
SELECT 1;
-- reverse: create index "workspace_consent_stated_by" to table: "workspaces"
DROP INDEX CONCURRENTLY "workspace_consent_stated_by";
