-- +goose NO TRANSACTION
-- +goose Up
-- The key of a Visitor is (workspace, Event source or none, id), the none counting as one value, and
-- an Event is found by the same three. Each new index is built before the old one goes, so no moment
-- is unprotected. A failed concurrent build leaves an invalid index: drop it before a retry.
-- create index "visitors_workspace_event_source_visitor_id" to table: "visitors"
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id" ON "visitors" ("workspace_id", "event_source_id", "visitor_id") NULLS NOT DISTINCT;
-- drop index "visitors_workspace_id_visitor_id" from table: "visitors"
DROP INDEX CONCURRENTLY "visitors_workspace_id_visitor_id";
-- create index "event_workspace_id_event_source_id_visitor_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_event_source_id_visitor_id" ON "events" ("workspace_id", "event_source_id", "visitor_id");
-- drop index "event_workspace_id_visitor_id" from table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_visitor_id";
-- create index "trackingattempt_workspace_id_event_source_id" to table: "tracking_attempts"
CREATE INDEX CONCURRENTLY "trackingattempt_workspace_id_event_source_id" ON "tracking_attempts" ("workspace_id", "event_source_id");

-- +goose Down
DROP INDEX CONCURRENTLY "trackingattempt_workspace_id_event_source_id";
CREATE INDEX CONCURRENTLY "event_workspace_id_visitor_id" ON "events" ("workspace_id", "visitor_id");
DROP INDEX CONCURRENTLY "event_workspace_id_event_source_id_visitor_id";
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_id_visitor_id" ON "visitors" ("workspace_id", "visitor_id");
DROP INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id";
