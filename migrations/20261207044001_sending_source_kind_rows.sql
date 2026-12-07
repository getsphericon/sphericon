-- +goose NO TRANSACTION
-- +goose Up
-- Rewrites every stored `automation:<id>` Sending source as the kind `automation` and the
-- Automation's id (the previous migration's columns), and every Event's `sendingSource` property
-- as the kind beside the `automationId` it already carries. The old keys of the opt-outs and the
-- stamps go first, since two Automations' rows of one Destination share the kind; the new ones
-- count their NULLs as one value, as every source but an Automation's has no automation_id.
DROP INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source";
DROP INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source";
UPDATE "unsubscribes" SET "automation_id" = substring("sending_source" FROM 12)::bigint, "sending_source" = 'automation' WHERE "sending_source" LIKE 'automation:%';
UPDATE "consent_stamps" SET "automation_id" = substring("sending_source" FROM 12)::bigint, "sending_source" = 'automation' WHERE "sending_source" LIKE 'automation:%';
UPDATE "captured_messages" SET "automation_id" = substring("sending_source" FROM 12)::bigint, "sending_source" = 'automation' WHERE "sending_source" LIKE 'automation:%';
UPDATE "outbound_messages" SET "sending_source" = 'automation' WHERE "sending_source" LIKE 'automation:%';
UPDATE "events" SET "properties" = jsonb_set("properties", '{sendingSource}', '"automation"') WHERE "properties"->>'sendingSource' LIKE 'automation:%';
ALTER TABLE "captured_messages" VALIDATE CONSTRAINT "captured_messages_automations_automation";
ALTER TABLE "consent_stamps" VALIDATE CONSTRAINT "consent_stamps_automations_automation";
ALTER TABLE "unsubscribes" VALIDATE CONSTRAINT "unsubscribes_automations_automation";
CREATE UNIQUE INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source" ON "unsubscribes" ("workspace_id", "channel", "destination", "sending_source", "automation_id") NULLS NOT DISTINCT;
CREATE UNIQUE INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source" ON "consent_stamps" ("workspace_id", "channel", "destination", "sending_source", "automation_id") NULLS NOT DISTINCT;
CREATE INDEX CONCURRENTLY "unsubscribes_workspace_id_automation_id" ON "unsubscribes" ("workspace_id", "automation_id");
CREATE INDEX CONCURRENTLY "consent_stamps_workspace_id_automation_id" ON "consent_stamps" ("workspace_id", "automation_id");
CREATE INDEX CONCURRENTLY "captured_messages_workspace_id_automation_id" ON "captured_messages" ("workspace_id", "automation_id");

-- +goose Down
DROP INDEX CONCURRENTLY "captured_messages_workspace_id_automation_id";
DROP INDEX CONCURRENTLY "consent_stamps_workspace_id_automation_id";
DROP INDEX CONCURRENTLY "unsubscribes_workspace_id_automation_id";
DROP INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source";
DROP INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source";
UPDATE "events" SET "properties" = jsonb_set("properties", '{sendingSource}', to_jsonb('automation:' || ("properties"->>'automationId'))) WHERE "properties"->>'sendingSource' = 'automation';
UPDATE "outbound_messages" SET "sending_source" = 'automation:' || "automation_id" WHERE "sending_source" = 'automation';
UPDATE "captured_messages" SET "sending_source" = 'automation:' || "automation_id", "automation_id" = NULL WHERE "sending_source" = 'automation';
UPDATE "consent_stamps" SET "sending_source" = 'automation:' || "automation_id", "automation_id" = NULL WHERE "sending_source" = 'automation';
UPDATE "unsubscribes" SET "sending_source" = 'automation:' || "automation_id", "automation_id" = NULL WHERE "sending_source" = 'automation';
CREATE UNIQUE INDEX CONCURRENTLY "consent_stamps_ws_channel_dest_source" ON "consent_stamps" ("workspace_id", "channel", "destination", "sending_source");
CREATE UNIQUE INDEX CONCURRENTLY "unsubscribes_ws_channel_dest_source" ON "unsubscribes" ("workspace_id", "channel", "destination", "sending_source");
