-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "staff_invitations" VALIDATE CONSTRAINT "staff_invitations_staff_members_sent_invitations";
-- create index "staffinvitation_invited_by" to table: "staff_invitations"
CREATE INDEX CONCURRENTLY "staffinvitation_invited_by" ON "staff_invitations" ("invited_by");

-- +goose Down
-- reverse: create index "staffinvitation_invited_by" to table: "staff_invitations"
DROP INDEX CONCURRENTLY "staffinvitation_invited_by";
