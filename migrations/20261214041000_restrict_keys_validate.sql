-- +goose NO TRANSACTION
-- +goose Up
-- validate the foreign keys the three previous migrations added NOT VALID
ALTER TABLE "contact_tags" VALIDATE CONSTRAINT "contact_tags_tag_id";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_email_templates_template";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_contacts_events";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_automation_runs_automation_run";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_contacts_contact";

-- +goose Down
-- validation has no reverse
SELECT 1;
