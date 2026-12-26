-- +goose Up
-- Deleting a Connection settles its unsettled Business event deliveries (ADR 0324). These are the ones
-- a Connection deleted before that left behind: nothing else ends them.
-- A waiting or failed delivery ends discarded, as a Member's discard ends it (ADR 0337).
UPDATE "business_event_deliveries" AS "delivery" SET
  "processing_state" = 'discarded',
  "operations" = CASE
    WHEN jsonb_typeof("delivery"."operations") = 'array' AND "delivery"."operations" <> '[]'::jsonb THEN (
      SELECT jsonb_agg(
        CASE
          WHEN "operation"."value" ->> 'Outcome' IN ('pending', 'failed') THEN jsonb_set("operation"."value", '{Outcome}', '"discarded"')
          ELSE "operation"."value"
        END ORDER BY "operation"."position")
      FROM jsonb_array_elements("delivery"."operations") WITH ORDINALITY AS "operation" ("value", "position"))
    ELSE "delivery"."operations"
  END,
  "normalized_delivery" = NULL,
  "identified_contact" = NULL,
  "person_digests" = NULL,
  "notification_facts_encrypted" = NULL,
  "settled_at" = now(),
  "updated_at" = now()
FROM "connections"
WHERE "connections"."id" = "delivery"."connection_id"
  AND "connections"."discarded_at" IS NOT NULL
  AND "delivery"."processing_state" IN ('pending', 'failed');
-- A Conflict nobody acknowledged ends with nobody named as having acknowledged it.
UPDATE "business_event_deliveries" AS "delivery" SET
  "conflict_acknowledged_at" = now(),
  "settled_at" = now(),
  "updated_at" = now()
FROM "connections"
WHERE "connections"."id" = "delivery"."connection_id"
  AND "connections"."discarded_at" IS NOT NULL
  AND "delivery"."processing_state" = 'conflict'
  AND "delivery"."conflict_acknowledged_at" IS NULL;

-- +goose Down
-- What was settled stays settled: the order data is gone.
