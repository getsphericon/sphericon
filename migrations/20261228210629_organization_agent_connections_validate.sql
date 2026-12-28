-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "organizationtoken_oauth_client_id" to table: "organization_tokens"
DROP INDEX CONCURRENTLY IF EXISTS "organizationtoken_oauth_client_id";
CREATE INDEX CONCURRENTLY "organizationtoken_oauth_client_id" ON "organization_tokens" ("oauth_client_id");
ALTER TABLE "organization_tokens" VALIDATE CONSTRAINT "organization_tokens_oauth_clients_organization_connections";

-- +goose Down
-- A validated key stays valid: the down of the migration before drops it.
DROP INDEX CONCURRENTLY IF EXISTS "organizationtoken_oauth_client_id";
