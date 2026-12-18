-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "event_source_identifies" VALIDATE CONSTRAINT "event_source_identifies_event_source_inputs_event_source_input";

-- Backfill provenance for Tracks received before a platform could have multiple inputs.
-- Named Tracks have no Visitor edge, so recover their platform from the durable receipt namespace.
UPDATE "events" AS event
SET "event_source_input_id" = input."id"
FROM "event_source_inputs" AS input
WHERE event."workspace_id" = input."workspace_id"
  AND input."is_default"
  AND event."event_source_input_id" IS NULL
  AND (
    event."event_source_id" = input."event_source_id"
    OR split_part(event."source_id", ':', 2) = 'event-source-' || input."event_source_id"::text
      AND split_part(event."source_id", ':', 1) = 'event.collected'
  );
ALTER TABLE "events" VALIDATE CONSTRAINT "events_event_source_inputs_event_source_input";

-- +goose Down
-- The preceding migrations remove the validated constraints.
SELECT 1;
