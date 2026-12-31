-- +goose Up
-- modify "consent_stamps" table
ALTER TABLE "consent_stamps" ADD COLUMN "whatsapp_start_occurred_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "consent_stamps" table
ALTER TABLE "consent_stamps" DROP COLUMN "whatsapp_start_occurred_at";
