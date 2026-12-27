-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "template_holds" VALIDATE CONSTRAINT "template_holds_integrations_template_holds";
ALTER TABLE "whatsapp_user_keys" VALIDATE CONSTRAINT "whatsapp_user_keys_contacts_contact";

-- +goose Down
-- A validated key stays valid: the down of 20261227073827_whatsapp_reference_keys.sql drops it.
SELECT 1;
