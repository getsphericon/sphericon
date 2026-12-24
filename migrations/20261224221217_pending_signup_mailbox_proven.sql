-- +goose Up
-- modify "pending_signups" table
ALTER TABLE "pending_signups" ADD COLUMN "mailbox_proven" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "pending_signups" table
ALTER TABLE "pending_signups" DROP COLUMN "mailbox_proven";
