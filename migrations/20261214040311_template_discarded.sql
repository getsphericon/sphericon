-- +goose Up
-- modify "email_templates" table
ALTER TABLE "email_templates" ADD COLUMN "discarded_at" timestamptz NULL;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_email_templates_template", ADD CONSTRAINT "outbound_messages_email_templates_template" FOREIGN KEY ("workspace_id", "template_id") REFERENCES "email_templates" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_email_templates_template", ADD CONSTRAINT "outbound_messages_email_templates_template" FOREIGN KEY ("workspace_id", "template_id") REFERENCES "email_templates" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (template_id);
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" DROP COLUMN "discarded_at";
