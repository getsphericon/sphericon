-- +goose Up
-- modify "invitations" table
ALTER TABLE "invitations" ADD COLUMN "organization_role" character varying NULL;

-- +goose Down
-- reverse: modify "invitations" table
ALTER TABLE "invitations" DROP COLUMN "organization_role";
