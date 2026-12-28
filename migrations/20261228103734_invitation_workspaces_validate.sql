-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
DROP INDEX CONCURRENTLY IF EXISTS "invitation_email";
CREATE INDEX CONCURRENTLY "invitation_email" ON "invitations" ("email");
DROP INDEX CONCURRENTLY IF EXISTS "invitation_organization_id";
CREATE INDEX CONCURRENTLY "invitation_organization_id" ON "invitations" ("organization_id");
ALTER TABLE "invitations" VALIDATE CONSTRAINT "invitations_organizations_invitations";

-- +goose Down
-- A validated key stays valid: the down of the migration before drops it.
DROP INDEX CONCURRENTLY IF EXISTS "invitation_organization_id";
DROP INDEX CONCURRENTLY IF EXISTS "invitation_email";
