-- +goose Up
-- modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" ADD COLUMN "previous_secret_encrypted" character varying NULL, ADD COLUMN "secret_rotated_at" timestamptz NULL, ADD COLUMN "previous_secret_expires_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" DROP COLUMN "previous_secret_expires_at", DROP COLUMN "secret_rotated_at", DROP COLUMN "previous_secret_encrypted";
