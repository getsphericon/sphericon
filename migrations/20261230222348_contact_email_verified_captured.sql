-- +goose Up
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "email_verified_captured" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "contacts" table
ALTER TABLE "contacts" DROP COLUMN "email_verified_captured";
