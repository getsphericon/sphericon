-- +goose Up
-- modify "template_holds" table
ALTER TABLE "template_holds" ADD CONSTRAINT "template_holds_integrations_template_holds" FOREIGN KEY ("workspace_id", "integration_id") REFERENCES "integrations" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
-- modify "whatsapp_user_keys" table
ALTER TABLE "whatsapp_user_keys" ADD CONSTRAINT "whatsapp_user_keys_contacts_contact" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (contact_id) NOT VALID;

-- +goose Down
-- reverse: modify "whatsapp_user_keys" table
ALTER TABLE "whatsapp_user_keys" DROP CONSTRAINT "whatsapp_user_keys_contacts_contact";
-- reverse: modify "template_holds" table
ALTER TABLE "template_holds" DROP CONSTRAINT "template_holds_integrations_template_holds";
