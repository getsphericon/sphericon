-- +goose Up
ALTER TABLE "engagement_tracking_consents" ADD COLUMN "erasure_contact_id" bigint NULL;

-- +goose Down
ALTER TABLE "engagement_tracking_consents" DROP COLUMN "erasure_contact_id";
