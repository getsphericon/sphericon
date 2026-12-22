-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "automation_runs" VALIDATE CONSTRAINT "automation_runs_firing_id_owner";
ALTER TABLE "automation_runs" VALIDATE CONSTRAINT "automation_runs_version_id_owner";
ALTER TABLE "automation_skipped_entries" VALIDATE CONSTRAINT "automation_skipped_entries_trigger_version_id_owner";
ALTER TABLE "onsite_form_daily_figures" VALIDATE CONSTRAINT "onsite_form_daily_figures_version_id_owner";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_automation_run_id_owner";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_broadcast_recipient_id_owner";
ALTER TABLE "rule_firings" VALIDATE CONSTRAINT "rule_firings_version_id_owner";

-- +goose Down
-- A validated key stays valid: the down of 20261222185035_owner_keys.sql drops it.
SELECT 1;
