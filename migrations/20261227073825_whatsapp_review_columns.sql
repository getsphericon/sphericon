-- +goose Up
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "whatsapp_template_name" character varying NULL, ADD COLUMN "whatsapp_template_language" character varying NULL;
-- modify "whatsapp_user_keys" table
ALTER TABLE "whatsapp_user_keys" ADD COLUMN "contact_id" bigint NULL;

-- +goose Down
-- reverse: modify "whatsapp_user_keys" table
ALTER TABLE "whatsapp_user_keys" DROP COLUMN "contact_id";
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "whatsapp_template_language", DROP COLUMN "whatsapp_template_name";
