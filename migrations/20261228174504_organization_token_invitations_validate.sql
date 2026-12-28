-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "invitation_organization_token_id" to table: "invitations"
DROP INDEX CONCURRENTLY IF EXISTS "invitation_organization_token_id";
CREATE INDEX CONCURRENTLY "invitation_organization_token_id" ON "invitations" ("organization_token_id");
ALTER TABLE "invitations" VALIDATE CONSTRAINT "invitations_organization_tokens_invitations";

-- +goose Down
-- A validated key stays valid: the down of the migration before drops it.
DROP INDEX CONCURRENTLY IF EXISTS "invitation_organization_token_id";
