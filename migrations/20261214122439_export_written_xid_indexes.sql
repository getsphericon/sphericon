-- +goose NO TRANSACTION
-- +goose Up
-- create index "auditentry_workspace_id_written_xid_id" to table: "audit_entries"
CREATE INDEX CONCURRENTLY "auditentry_workspace_id_written_xid_id" ON "audit_entries" ("workspace_id", "written_xid", "id");
-- create index "contact_workspace_id_written_xid_id" to table: "contacts"
CREATE INDEX CONCURRENTLY "contact_workspace_id_written_xid_id" ON "contacts" ("workspace_id", "written_xid", "id");
-- create index "erasure_workspace_id_written_xid_id" to table: "erasures"
CREATE INDEX CONCURRENTLY "erasure_workspace_id_written_xid_id" ON "erasures" ("workspace_id", "written_xid", "id");
-- create index "event_workspace_id_written_xid_id" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_written_xid_id" ON "events" ("workspace_id", "written_xid", "id");
-- create index "outboundmessage_workspace_id_written_xid_id" to table: "outbound_messages"
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_written_xid_id" ON "outbound_messages" ("workspace_id", "written_xid", "id");
-- create index "removal_workspace_id_written_xid_id" to table: "removals"
CREATE INDEX CONCURRENTLY "removal_workspace_id_written_xid_id" ON "removals" ("workspace_id", "written_xid", "id");
-- drop index "auditentry_workspace_id_updated_at_id" from table: "audit_entries"
DROP INDEX CONCURRENTLY "auditentry_workspace_id_updated_at_id";
-- drop index "contact_workspace_id_updated_at_id" from table: "contacts"
DROP INDEX CONCURRENTLY "contact_workspace_id_updated_at_id";
-- drop index "erasure_workspace_id_updated_at_id" from table: "erasures"
DROP INDEX CONCURRENTLY "erasure_workspace_id_updated_at_id";
-- drop index "event_workspace_id_updated_at_id" from table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_updated_at_id";
-- drop index "outboundmessage_workspace_id_updated_at_id" from table: "outbound_messages"
DROP INDEX CONCURRENTLY "outboundmessage_workspace_id_updated_at_id";
-- drop index "removal_workspace_id_updated_at_id" from table: "removals"
DROP INDEX CONCURRENTLY "removal_workspace_id_updated_at_id";

-- +goose Down
CREATE INDEX CONCURRENTLY "auditentry_workspace_id_updated_at_id" ON "audit_entries" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "auditentry_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "contact_workspace_id_updated_at_id" ON "contacts" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "contact_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "erasure_workspace_id_updated_at_id" ON "erasures" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "erasure_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "event_workspace_id_updated_at_id" ON "events" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "event_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "outboundmessage_workspace_id_updated_at_id" ON "outbound_messages" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "outboundmessage_workspace_id_written_xid_id";
CREATE INDEX CONCURRENTLY "removal_workspace_id_updated_at_id" ON "removals" ("workspace_id", "updated_at", "id");
DROP INDEX CONCURRENTLY "removal_workspace_id_written_xid_id";
