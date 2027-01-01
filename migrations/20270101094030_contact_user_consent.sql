-- +goose Up
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "user_consent_applied_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "contacts" table
ALTER TABLE "contacts" DROP COLUMN "user_consent_applied_at";
