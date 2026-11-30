-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "sending_started_at" timestamptz NULL;
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "pruned_message_tracking" character varying NULL;
ALTER TABLE "events" ADD CONSTRAINT "events_pruned_message_tracking_check" CHECK ((pruned_message_tracking)::text = ANY ((ARRAY['tracked'::character varying, 'untracked'::character varying])::text[])) NOT VALID;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP CONSTRAINT "events_pruned_message_tracking_check", DROP COLUMN "pruned_message_tracking";
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "sending_started_at";
