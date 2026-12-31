-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "contacts_workspace_id_email_verified_connection" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contacts_workspace_id_email_verified_connection";
CREATE INDEX CONCURRENTLY "contacts_workspace_id_email_verified_connection" ON "contacts" ("workspace_id", "email_verified_connection_id", "id") WHERE (email_verified_connection_id IS NOT NULL);
ALTER TABLE "contacts" VALIDATE CONSTRAINT "contacts_connections_email_verified_connection";

-- +goose Down
-- A validated key stays valid: the down of the migration before drops it.
DROP INDEX CONCURRENTLY IF EXISTS "contacts_workspace_id_email_verified_connection";
