-- +goose Up
ALTER TABLE "automation_runs" ADD CONSTRAINT "automation_runs_firing_id_owner" FOREIGN KEY ("workspace_id", "contact_id", "firing_id") REFERENCES "rule_firings" ("workspace_id", "contact_id", "id") ON UPDATE CASCADE ON DELETE SET NULL (firing_id) NOT VALID;
ALTER TABLE "automation_runs" ADD CONSTRAINT "automation_runs_version_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "version_id") REFERENCES "automation_versions" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;
ALTER TABLE "automation_skipped_entries" ADD CONSTRAINT "automation_skipped_entries_trigger_version_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "trigger_version_id") REFERENCES "automation_versions" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (trigger_version_id) NOT VALID;
ALTER TABLE "onsite_form_daily_figures" ADD CONSTRAINT "onsite_form_daily_figures_version_id_owner" FOREIGN KEY ("workspace_id", "onsite_form_id", "version_id") REFERENCES "onsite_form_versions" ("workspace_id", "onsite_form_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
ALTER TABLE "outbound_messages" ADD CONSTRAINT "outbound_messages_automation_run_id_owner" FOREIGN KEY ("workspace_id", "automation_id", "automation_run_id") REFERENCES "automation_runs" ("workspace_id", "automation_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (automation_run_id) NOT VALID;
ALTER TABLE "outbound_messages" ADD CONSTRAINT "outbound_messages_broadcast_recipient_id_owner" FOREIGN KEY ("workspace_id", "broadcast_id", "broadcast_recipient_id") REFERENCES "broadcast_recipients" ("workspace_id", "broadcast_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (broadcast_recipient_id) NOT VALID;
ALTER TABLE "rule_firings" ADD CONSTRAINT "rule_firings_version_id_owner" FOREIGN KEY ("workspace_id", "rule_id", "version_id") REFERENCES "rule_versions" ("workspace_id", "rule_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;

-- +goose Down
ALTER TABLE "rule_firings" DROP CONSTRAINT "rule_firings_version_id_owner";
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_broadcast_recipient_id_owner";
ALTER TABLE "outbound_messages" DROP CONSTRAINT "outbound_messages_automation_run_id_owner";
ALTER TABLE "onsite_form_daily_figures" DROP CONSTRAINT "onsite_form_daily_figures_version_id_owner";
ALTER TABLE "automation_skipped_entries" DROP CONSTRAINT "automation_skipped_entries_trigger_version_id_owner";
ALTER TABLE "automation_runs" DROP CONSTRAINT "automation_runs_version_id_owner";
ALTER TABLE "automation_runs" DROP CONSTRAINT "automation_runs_firing_id_owner";
