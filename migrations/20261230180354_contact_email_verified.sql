-- +goose Up
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "email_verified_at" timestamptz NULL, ADD COLUMN "email_verified_via" character varying NULL;

-- +goose Down
-- reverse: modify "contacts" table
ALTER TABLE "contacts" DROP COLUMN "email_verified_via", DROP COLUMN "email_verified_at";
