-- +goose Up
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "linked_on_recording" boolean NOT NULL DEFAULT false, ADD COLUMN "rule_caused" boolean NOT NULL DEFAULT false;
-- modify "rule_version_triggers" table
ALTER TABLE "rule_version_triggers" ADD COLUMN "channels" jsonb NULL, ADD COLUMN "channel_snapshot" jsonb NULL, ADD COLUMN "filter" jsonb NULL;

-- +goose Down
-- reverse: modify "rule_version_triggers" table
ALTER TABLE "rule_version_triggers" DROP COLUMN "filter", DROP COLUMN "channel_snapshot", DROP COLUMN "channels";
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "rule_caused", DROP COLUMN "linked_on_recording";
