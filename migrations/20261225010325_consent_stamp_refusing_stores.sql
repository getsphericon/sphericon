-- +goose Up
-- modify "consent_stamps" table
ALTER TABLE "consent_stamps" ADD COLUMN "refusing_stores" jsonb NULL;

-- +goose Down
-- reverse: modify "consent_stamps" table
ALTER TABLE "consent_stamps" DROP COLUMN "refusing_stores";
