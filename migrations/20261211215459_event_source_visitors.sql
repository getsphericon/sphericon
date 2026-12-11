-- +goose NO TRANSACTION
-- +goose Up
-- A Visitor may belong to an Event source (ADR 0236): its anonymousId is a Visitor of its own, apart
-- from the tracker's of the same id. The key of a Visitor is (workspace, Event source or none, id),
-- the none counting as one value.
-- create index "event_sources_workspace_id_id" to table: "event_sources"
CREATE UNIQUE INDEX CONCURRENTLY "event_sources_workspace_id_id" ON "event_sources" ("workspace_id", "id");
-- modify "visitors" table
ALTER TABLE "visitors" ADD COLUMN "event_source_id" bigint NULL;
ALTER TABLE "visitors" ADD CONSTRAINT "visitors_event_sources_visitors" FOREIGN KEY ("workspace_id", "event_source_id") REFERENCES "event_sources" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE NOT VALID;
ALTER TABLE "visitors" VALIDATE CONSTRAINT "visitors_event_sources_visitors";
-- Build the new key before the old one goes, so no moment is unprotected. A failed concurrent build
-- leaves an invalid index: drop it before a retry.
-- create index "visitors_workspace_event_source_visitor_id" to table: "visitors"
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id" ON "visitors" ("workspace_id", "event_source_id", "visitor_id") NULLS NOT DISTINCT;
-- drop index "visitors_workspace_id_visitor_id" from table: "visitors"
DROP INDEX CONCURRENTLY "visitors_workspace_id_visitor_id";

-- +goose Down
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_id_visitor_id" ON "visitors" ("workspace_id", "visitor_id");
DROP INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id";
ALTER TABLE "visitors" DROP CONSTRAINT "visitors_event_sources_visitors", DROP COLUMN "event_source_id";
DROP INDEX CONCURRENTLY "event_sources_workspace_id_id";
