-- +goose Up
-- modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_contacts_events", ADD CONSTRAINT "events_contacts_events" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_automation_runs_automation_run", DROP CONSTRAINT "outbound_messages_contacts_contact", ADD CONSTRAINT "outbound_messages_automation_runs_automation_run" FOREIGN KEY ("workspace_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID, ADD CONSTRAINT "outbound_messages_contacts_contact" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_contacts_contact", DROP CONSTRAINT "outbound_messages_automation_runs_automation_run", ADD CONSTRAINT "outbound_messages_contacts_contact" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (contact_id), ADD CONSTRAINT "outbound_messages_automation_runs_automation_run" FOREIGN KEY ("workspace_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_run_id);
-- reverse: modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_contacts_events", ADD CONSTRAINT "events_contacts_events" FOREIGN KEY ("workspace_id", "contact_id") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (contact_id);
