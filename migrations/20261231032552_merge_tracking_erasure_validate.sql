-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "engagement_tracking_consents" VALIDATE CONSTRAINT "engagement_tracking_consents_contacts_erasure_contact";

-- +goose Down
-- The preceding migration drops the validated key on rollback.
SELECT 1;
