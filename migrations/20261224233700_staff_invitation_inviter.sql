-- +goose Up
-- modify "staff_invitations" table
ALTER TABLE "staff_invitations" ADD COLUMN "invited_by" bigint NULL, ADD CONSTRAINT "staff_invitations_staff_members_sent_invitations" FOREIGN KEY ("invited_by") REFERENCES "staff_members" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "staff_invitations" table
ALTER TABLE "staff_invitations" DROP CONSTRAINT "staff_invitations_staff_members_sent_invitations", DROP COLUMN "invited_by";
