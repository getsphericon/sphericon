-- +goose NO TRANSACTION
-- +goose Up
-- Validates the checks and the foreign keys the previous migration added NOT VALID, and builds the
-- indexes of the new references concurrently: the credited version and Step of an Order, and the
-- version and Step of an Event (partial, as most Events name no Automation version).
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_provenance_check";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_automation_step_check";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_automation_versions_automation_version";
ALTER TABLE "orders" VALIDATE CONSTRAINT "orders_credited_send_check";
ALTER TABLE "orders" VALIDATE CONSTRAINT "orders_automation_versions_credited_version";
CREATE INDEX CONCURRENTLY "event_workspace_id_automation_version_id_automation_step_id" ON "events" ("workspace_id", "automation_version_id", "automation_step_id") WHERE (automation_version_id IS NOT NULL);
CREATE INDEX CONCURRENTLY "order_workspace_id_credited_version_id_credited_step_id" ON "orders" ("workspace_id", "credited_version_id", "credited_step_id");

-- +goose Down
DROP INDEX CONCURRENTLY "order_workspace_id_credited_version_id_credited_step_id";
DROP INDEX CONCURRENTLY "event_workspace_id_automation_version_id_automation_step_id";
