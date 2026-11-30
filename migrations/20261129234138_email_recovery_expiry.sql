-- +goose Up
-- modify "email_change_recoveries" table
ALTER TABLE "email_change_recoveries" ADD COLUMN "expires_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "email_change_recoveries" table
ALTER TABLE "email_change_recoveries" DROP COLUMN "expires_at";
