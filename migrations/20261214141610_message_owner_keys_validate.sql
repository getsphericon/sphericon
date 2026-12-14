-- +goose NO TRANSACTION
-- +goose Up
-- validate the owner keys the previous migration added NOT VALID
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_automation_run_id_owner";
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_broadcast_recipient_id_owner";

-- +goose Down
-- validation has no reverse
SELECT 1;
