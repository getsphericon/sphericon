-- +goose Up
-- Carry the platform's Identify receipts into its Default input.
ALTER TABLE "event_source_identifies" DROP CONSTRAINT "event_source_identifies_event_sources_event_source";
-- squawk-ignore require-concurrent-index-deletion
DROP INDEX "event_source_identifies_source_message_key";
ALTER TABLE "event_source_identifies" RENAME COLUMN "event_source_id" TO "event_source_input_id";
UPDATE "event_source_identifies" AS receipt
SET "event_source_input_id" = input."id"
FROM "event_source_inputs" AS input
WHERE input."workspace_id" = receipt."workspace_id"
  AND input."event_source_id" = receipt."event_source_input_id"
  AND input."is_default";
ALTER TABLE "event_source_identifies" ADD CONSTRAINT "event_source_identifies_event_source_inputs_event_source_input" FOREIGN KEY ("workspace_id", "event_source_input_id") REFERENCES "event_source_inputs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
-- squawk-ignore require-concurrent-index-creation
CREATE UNIQUE INDEX "event_source_identifies_input_message_key" ON "event_source_identifies" ("workspace_id", "event_source_input_id", "message_id_hash");
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "event_source_input_id" bigint NULL;
ALTER TABLE "events" ADD CONSTRAINT "events_event_source_inputs_event_source_input" FOREIGN KEY ("workspace_id", "event_source_input_id") REFERENCES "event_source_inputs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;
-- squawk-ignore require-concurrent-index-creation
CREATE INDEX "event_workspace_id_event_source_input_id" ON "events" ("workspace_id", "event_source_input_id") WHERE (event_source_input_id IS NOT NULL);

-- +goose Down
-- reverse: create index "event_workspace_id_event_source_input_id" to table: "events"
DROP INDEX "event_workspace_id_event_source_input_id";
-- reverse: modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_event_source_inputs_event_source_input", DROP COLUMN "event_source_input_id";
-- reverse: create index "event_source_identifies_input_message_key" to table: "event_source_identifies"
DROP INDEX "event_source_identifies_input_message_key";
-- Keep the latest receipt for each platform and message ID.
DELETE FROM "event_source_identifies"
WHERE "id" IN (
  SELECT "id"
  FROM (
    SELECT receipt."id", row_number() OVER (
      PARTITION BY receipt."workspace_id", input."event_source_id", receipt."message_id_hash"
      ORDER BY receipt."created_at" DESC, receipt."id" DESC
    ) AS rank
    FROM "event_source_identifies" AS receipt
    JOIN "event_source_inputs" AS input
      ON input."workspace_id" = receipt."workspace_id" AND input."id" = receipt."event_source_input_id"
  ) AS ranked
  WHERE rank > 1
);
ALTER TABLE "event_source_identifies" DROP CONSTRAINT "event_source_identifies_event_source_inputs_event_source_input";
ALTER TABLE "event_source_identifies" RENAME COLUMN "event_source_input_id" TO "event_source_id";
UPDATE "event_source_identifies" AS receipt
SET "event_source_id" = input."event_source_id"
FROM "event_source_inputs" AS input
WHERE input."workspace_id" = receipt."workspace_id"
  AND input."id" = receipt."event_source_id";
ALTER TABLE "event_source_identifies" ADD CONSTRAINT "event_source_identifies_event_sources_event_source" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE;
CREATE UNIQUE INDEX "event_source_identifies_source_message_key" ON "event_source_identifies" ("workspace_id", "event_source_id", "message_id_hash");
