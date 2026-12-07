-- +goose Up
-- A Sending source is a kind and, for an Automation, its id (sendingsource.Source), no longer the
-- text `automation:<id>`: the Unsubscribe, the consent stamp and the Captured message name the
-- Automation of an `automation` source in automation_id, the Outbound message by the automation_id
-- it already has. The foreign keys are added NOT VALID; the next migration (20261206234405)
-- rewrites the rows, validates the keys and rebuilds the keys of the opt-outs and the stamps.
-- modify "captured_messages" table
ALTER TABLE "captured_messages" ADD COLUMN "automation_id" bigint NULL, ADD CONSTRAINT "captured_messages_automations_automation" FOREIGN KEY ("workspace_id", "automation_id") REFERENCES "automations" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "consent_stamps" table
ALTER TABLE "consent_stamps" ADD COLUMN "automation_id" bigint NULL, ADD CONSTRAINT "consent_stamps_automations_automation" FOREIGN KEY ("workspace_id", "automation_id") REFERENCES "automations" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "unsubscribes" table
ALTER TABLE "unsubscribes" ADD COLUMN "automation_id" bigint NULL, ADD CONSTRAINT "unsubscribes_automations_automation" FOREIGN KEY ("workspace_id", "automation_id") REFERENCES "automations" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
ALTER TABLE "unsubscribes" DROP CONSTRAINT "unsubscribes_automations_automation", DROP COLUMN "automation_id";
ALTER TABLE "consent_stamps" DROP CONSTRAINT "consent_stamps_automations_automation", DROP COLUMN "automation_id";
ALTER TABLE "captured_messages" DROP CONSTRAINT "captured_messages_automations_automation", DROP COLUMN "automation_id";
