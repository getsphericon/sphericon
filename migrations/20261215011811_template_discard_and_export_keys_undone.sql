-- +goose Up
-- modify "contact_tags" table
ALTER TABLE "contact_tags" DROP CONSTRAINT "contact_tags_tag_id", ADD CONSTRAINT "contact_tags_tag_id" FOREIGN KEY ("workspace_id", "tag_id") REFERENCES "tags" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
-- modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_contacts_events", ADD CONSTRAINT "events_contacts_events" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (contact_id) NOT VALID;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_automation_run_id_owner", DROP CONSTRAINT "outbound_messages_automation_runs_automation_run", DROP CONSTRAINT "outbound_messages_contacts_contact", DROP CONSTRAINT "outbound_messages_email_templates_template", ADD CONSTRAINT "outbound_messages_automation_run_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_run_id) NOT VALID, ADD CONSTRAINT "outbound_messages_automation_runs_automation_run" FOREIGN KEY ("workspace_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_run_id) NOT VALID, ADD CONSTRAINT "outbound_messages_contacts_contact" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (contact_id) NOT VALID, ADD CONSTRAINT "outbound_messages_email_templates_template" FOREIGN KEY ("workspace_id", "template_id") REFERENCES "email_templates" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (template_id) NOT VALID;
-- a discarded Template was deleted: it goes now, its messages losing their template_id by the key above
DELETE FROM "email_templates" WHERE "discarded_at" IS NOT NULL;
-- modify "email_templates" table
ALTER TABLE "email_templates" DROP COLUMN "discarded_at";
-- the template.discard audit action is gone: what it recorded was the deletion of a Template
UPDATE "audit_entries" SET "action" = 'template.delete' WHERE "action" = 'template.discard';

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_email_templates_template", DROP CONSTRAINT "outbound_messages_contacts_contact", DROP CONSTRAINT "outbound_messages_automation_runs_automation_run", DROP CONSTRAINT "outbound_messages_automation_run_id_owner", ADD CONSTRAINT "outbound_messages_email_templates_template" FOREIGN KEY ("workspace_id", "template_id") REFERENCES "email_templates" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT, ADD CONSTRAINT "outbound_messages_contacts_contact" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT, ADD CONSTRAINT "outbound_messages_automation_runs_automation_run" FOREIGN KEY ("workspace_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT, ADD CONSTRAINT "outbound_messages_automation_run_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT;
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" ADD COLUMN "discarded_at" timestamptz NULL;
-- reverse: modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_contacts_events", ADD CONSTRAINT "events_contacts_events" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT;
-- reverse: modify "contact_tags" table
ALTER TABLE "contact_tags" DROP CONSTRAINT "contact_tags_tag_id", ADD CONSTRAINT "contact_tags_tag_id" FOREIGN KEY ("workspace_id", "tag_id") REFERENCES "tags" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT;
