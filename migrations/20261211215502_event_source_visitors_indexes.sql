-- +goose NO TRANSACTION
-- +goose Up
-- The key of a Visitor is (workspace, Event source or none, id), the none counting as one value. Build
-- the new key before the old one goes, so no moment is unprotected. A failed concurrent build leaves an
-- invalid index: drop it before a retry.
-- create index "visitors_workspace_event_source_visitor_id" to table: "visitors"
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id" ON "visitors" ("workspace_id", "event_source_id", "visitor_id") NULLS NOT DISTINCT;
-- drop index "visitors_workspace_id_visitor_id" from table: "visitors"
DROP INDEX CONCURRENTLY "visitors_workspace_id_visitor_id";

-- +goose Down
CREATE UNIQUE INDEX CONCURRENTLY "visitors_workspace_id_visitor_id" ON "visitors" ("workspace_id", "visitor_id");
DROP INDEX CONCURRENTLY "visitors_workspace_event_source_visitor_id";
