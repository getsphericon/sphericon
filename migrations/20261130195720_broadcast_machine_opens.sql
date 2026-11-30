-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "sending_started_at" timestamptz NULL;
-- A Broadcast that began sending before the column existed takes its creation as its start: none of
-- its Events is older, so its machine count turns unknown no later than its true horizon (ADR 0189).
UPDATE "broadcasts" SET "sending_started_at" = "created_at" WHERE "status" NOT IN ('draft', 'scheduled');
ALTER TABLE "broadcasts" ADD CONSTRAINT "broadcasts_sending_started_at_check" CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'scheduled'::character varying])::text[])) OR (sending_started_at IS NOT NULL)) NOT VALID;
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "pruned_message_tracking" character varying NULL;
ALTER TABLE "events" ADD CONSTRAINT "events_pruned_message_tracking_check" CHECK ((pruned_message_tracking)::text = ANY ((ARRAY['tracked'::character varying, 'untracked'::character varying])::text[])) NOT VALID;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_pruned_message_tracking_check", DROP COLUMN "pruned_message_tracking";
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP CONSTRAINT "broadcasts_sending_started_at_check", DROP COLUMN "sending_started_at";
