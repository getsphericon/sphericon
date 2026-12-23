-- +goose Up
-- The whole unique indexes take the names the owning module declares.
ALTER INDEX "outbound_messages_workspace_id_broadcast_recipient_id_whole" RENAME TO "outbound_messages_workspace_id_broadcast_recipient_id_key";
ALTER INDEX "outbound_messages_workspace_id_automation_run_id_step_whole" RENAME TO "outbound_messages_workspace_id_automation_run_id_step_key";

-- +goose Down
ALTER INDEX "outbound_messages_workspace_id_automation_run_id_step_key" RENAME TO "outbound_messages_workspace_id_automation_run_id_step_whole";
ALTER INDEX "outbound_messages_workspace_id_broadcast_recipient_id_key" RENAME TO "outbound_messages_workspace_id_broadcast_recipient_id_whole";
