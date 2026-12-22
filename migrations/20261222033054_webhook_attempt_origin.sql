-- +goose Up
-- modify "webhook_attempt" table: the rows kept so far were all made by a delivery job or a test
-- send; the default backfills them as the schedule's and is dropped, so every writer names its own.
ALTER TABLE "webhook_attempt" ADD COLUMN "origin" character varying NOT NULL DEFAULT 'schedule';
ALTER TABLE "webhook_attempt" ALTER COLUMN "origin" DROP DEFAULT;

-- +goose Down
-- reverse: modify "webhook_attempt" table
ALTER TABLE "webhook_attempt" DROP COLUMN "origin";
