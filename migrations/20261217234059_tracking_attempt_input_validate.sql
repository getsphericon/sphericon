-- +goose NO TRANSACTION
-- +goose Up
-- Carry recent platform diagnostics into the input that received those attempts before the upgrade.
UPDATE "tracking_attempts" AS attempt
SET "event_source_input_id" = input."id"
FROM "event_source_inputs" AS input
WHERE input."workspace_id" = attempt."workspace_id"
  AND input."event_source_id" = attempt."event_source_id"
  AND input."is_default"
  AND attempt."event_source_input_id" IS NULL;

ALTER TABLE "tracking_attempts" VALIDATE CONSTRAINT "tracking_attempts_event_source_inputs_event_source_input";

-- +goose Down
SELECT 1;
