-- +goose Up
-- A Visitor, an Event and a Tracking attempt name the Event source whose anonymousId they carry (ADR
-- 0236), null for the tracker's: the two are separate namespaces. The composite foreign keys (ADR 0017)
-- are added NOT VALID and validated by the next migration. An Event source's row is deleted only with
-- its Workspace, after its Events and attempts, so those two keys refuse a delete (NO ACTION) where the
-- Visitors' cascade.
-- modify "visitors" table
ALTER TABLE "visitors" ADD COLUMN "event_source_id" bigint NULL;
ALTER TABLE "visitors" ADD CONSTRAINT "visitors_event_sources_visitors" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "event_source_id" bigint NULL;
ALTER TABLE "events" ADD CONSTRAINT "events_event_sources_event_source" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;
-- modify "tracking_attempts" table
ALTER TABLE "tracking_attempts" ADD COLUMN "event_source_id" bigint NULL;
ALTER TABLE "tracking_attempts" ADD CONSTRAINT "tracking_attempts_event_sources_event_source" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;

-- +goose Down
ALTER TABLE "tracking_attempts" DROP CONSTRAINT "tracking_attempts_event_sources_event_source", DROP COLUMN "event_source_id";
ALTER TABLE "events" DROP CONSTRAINT "events_event_sources_event_source", DROP COLUMN "event_source_id";
ALTER TABLE "visitors" DROP CONSTRAINT "visitors_event_sources_visitors", DROP COLUMN "event_source_id";
