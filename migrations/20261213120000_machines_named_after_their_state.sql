-- +goose Up
-- A machine held in an enum is named <x>_state, <x> naming what changes, and one held in a moment
-- <x>_at (ADR 0243). The columns and the indexes named after them are renamed in place: the rows
-- keep their values, and a partial index's predicate follows its column.
ALTER TABLE "automation_runs" RENAME COLUMN "status" TO "progress_state";
ALTER TABLE "broadcasts" RENAME COLUMN "status" TO "send_state";
ALTER TABLE "outbound_messages" RENAME COLUMN "status" TO "delivery_state";
ALTER INDEX "outboundmessage_workspace_id_broadcast_id_status" RENAME TO "outboundmessage_workspace_id_broadcast_id_delivery_state";
ALTER TABLE "staff_invitations" RENAME COLUMN "delivery_status" TO "delivery_state";
ALTER TABLE "tracking_domains" RENAME COLUMN "role" TO "rotation_state";
ALTER TABLE "tracking_domains" RENAME COLUMN "state" TO "serving_state";
ALTER TABLE "tracking_domains" RENAME COLUMN "state_changed_at" TO "serving_state_changed_at";
ALTER INDEX "trackingdomain_workspace_id_role" RENAME TO "trackingdomain_workspace_id_rotation_state";
ALTER TABLE "contact_imports" RENAME COLUMN "state" TO "progress_state";
ALTER INDEX "contactimport_workspace_id_state" RENAME TO "contactimport_workspace_id_progress_state";
ALTER TABLE "automation_occurrence_cursors" RENAME COLUMN "span_start" TO "span_started_at";
ALTER TABLE "automation_occurrence_cursors" RENAME COLUMN "decided_through" TO "decided_through_at";

-- +goose Down
ALTER TABLE "automation_occurrence_cursors" RENAME COLUMN "decided_through_at" TO "decided_through";
ALTER TABLE "automation_occurrence_cursors" RENAME COLUMN "span_started_at" TO "span_start";
ALTER INDEX "contactimport_workspace_id_progress_state" RENAME TO "contactimport_workspace_id_state";
ALTER TABLE "contact_imports" RENAME COLUMN "progress_state" TO "state";
ALTER INDEX "trackingdomain_workspace_id_rotation_state" RENAME TO "trackingdomain_workspace_id_role";
ALTER TABLE "tracking_domains" RENAME COLUMN "serving_state_changed_at" TO "state_changed_at";
ALTER TABLE "tracking_domains" RENAME COLUMN "serving_state" TO "state";
ALTER TABLE "tracking_domains" RENAME COLUMN "rotation_state" TO "role";
ALTER TABLE "staff_invitations" RENAME COLUMN "delivery_state" TO "delivery_status";
ALTER INDEX "outboundmessage_workspace_id_broadcast_id_delivery_state" RENAME TO "outboundmessage_workspace_id_broadcast_id_status";
ALTER TABLE "outbound_messages" RENAME COLUMN "delivery_state" TO "status";
ALTER TABLE "broadcasts" RENAME COLUMN "send_state" TO "status";
ALTER TABLE "automation_runs" RENAME COLUMN "progress_state" TO "status";
