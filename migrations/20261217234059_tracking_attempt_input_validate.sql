-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "tracking_attempts" VALIDATE CONSTRAINT "tracking_attempts_event_source_inputs_event_source_input";

-- +goose Down
SELECT 1;
