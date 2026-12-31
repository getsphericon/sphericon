-- +goose Up
ALTER TABLE "engagement_tracking_consents" ADD CONSTRAINT "engagement_tracking_consents_contacts_erasure_contact" FOREIGN KEY ("workspace_id", "erasure_contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (erasure_contact_id) NOT VALID;

-- +goose Down
ALTER TABLE "engagement_tracking_consents" DROP CONSTRAINT "engagement_tracking_consents_contacts_erasure_contact";
