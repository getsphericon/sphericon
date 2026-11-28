-- +goose NO TRANSACTION
-- +goose Up
-- Validates the reason checks the previous migration added NOT VALID.
ALTER TABLE "outbound_messages" VALIDATE CONSTRAINT "outbound_messages_skipped_reason_check";
ALTER TABLE "automation_step_records" VALIDATE CONSTRAINT "automation_step_records_skip_reason_check";

-- +goose Down
