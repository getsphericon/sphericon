-- +goose NO TRANSACTION
-- +goose Up
-- No build blocks a write. A run that stopped half way is run again from the top: a build first drops
-- what is left of itself, an invalid index included.
-- create index "analyticsremoval_workspace_id_written_xid_id" to table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "analyticsremoval_workspace_id_written_xid_id" ON "analytics_removals" ("workspace_id", "written_xid", "id");
-- create index "contact_workspace_id_written_xid_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "contact_workspace_id_written_xid_id" ON "contacts" ("workspace_id", "written_xid", "id");
-- create index "contact_written_xid_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_written_xid_id";
CREATE INDEX CONCURRENTLY "contact_written_xid_id" ON "contacts" ("written_xid", "id");
-- create index "event_workspace_id_written_xid_id" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "event_workspace_id_written_xid_id" ON "events" ("workspace_id", "written_xid", "id");
-- create index "ordermovement_workspace_id_written_xid_id" to table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "ordermovement_workspace_id_written_xid_id" ON "order_movements" ("workspace_id", "written_xid", "id");
-- create index "order_workspace_id_written_xid_id" to table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "order_workspace_id_written_xid_id" ON "orders" ("workspace_id", "written_xid", "id");

-- +goose Down
-- reverse: create index "order_workspace_id_written_xid_id" to table: "orders"
DROP INDEX CONCURRENTLY IF EXISTS "order_workspace_id_written_xid_id";
-- reverse: create index "ordermovement_workspace_id_written_xid_id" to table: "order_movements"
DROP INDEX CONCURRENTLY IF EXISTS "ordermovement_workspace_id_written_xid_id";
-- reverse: create index "event_workspace_id_written_xid_id" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_written_xid_id";
-- reverse: create index "contact_written_xid_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_written_xid_id";
-- reverse: create index "contact_workspace_id_written_xid_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_workspace_id_written_xid_id";
-- reverse: create index "analyticsremoval_workspace_id_written_xid_id" to table: "analytics_removals"
DROP INDEX CONCURRENTLY IF EXISTS "analyticsremoval_workspace_id_written_xid_id";
