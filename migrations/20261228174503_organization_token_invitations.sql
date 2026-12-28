-- +goose Up
-- modify "organization_idempotency_keys" table
ALTER TABLE "organization_idempotency_keys" ADD COLUMN "made_invitations" bytea NULL;
-- modify "invitations" table
ALTER TABLE "invitations" ADD COLUMN "organization_token_id" bigint NULL, ADD CONSTRAINT "invitations_organization_tokens_invitations" FOREIGN KEY ("organization_token_id") REFERENCES "organization_tokens" ("id") ON UPDATE NO ACTION ON DELETE SET NULL;
-- create index "invitation_organization_token_id" to table: "invitations"
CREATE INDEX "invitation_organization_token_id" ON "invitations" ("organization_token_id");

-- +goose Down
-- reverse: create index "invitation_organization_token_id" to table: "invitations"
DROP INDEX "invitation_organization_token_id";
-- reverse: modify "invitations" table
ALTER TABLE "invitations" DROP CONSTRAINT "invitations_organization_tokens_invitations", DROP COLUMN "organization_token_id";
-- reverse: modify "organization_idempotency_keys" table
ALTER TABLE "organization_idempotency_keys" DROP COLUMN "made_invitations";
