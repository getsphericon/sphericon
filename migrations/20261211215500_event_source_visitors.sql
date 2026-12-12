-- +goose Up
-- A Visitor may belong to an Event source (ADR 0236): its anonymousId is a Visitor of its own, apart
-- from the tracker's of the same id.
-- modify "visitors" table
ALTER TABLE "visitors" ADD COLUMN "event_source_id" bigint NULL;
ALTER TABLE "visitors" ADD CONSTRAINT "visitors_event_sources_visitors" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;

-- +goose Down
ALTER TABLE "visitors" DROP CONSTRAINT "visitors_event_sources_visitors", DROP COLUMN "event_source_id";
