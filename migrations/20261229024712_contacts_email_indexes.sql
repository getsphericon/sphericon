-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "contact_workspace_id_email_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_workspace_id_email_id";
CREATE INDEX CONCURRENTLY "contact_workspace_id_email_id" ON "contacts" ("workspace_id", "email", "id");
-- create index "contacts_workspace_id_email_descending" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contacts_workspace_id_email_descending";
CREATE INDEX CONCURRENTLY "contacts_workspace_id_email_descending" ON "contacts" ("workspace_id", "email" DESC NULLS LAST, "id" DESC);

-- +goose Down
-- reverse: create index "contacts_workspace_id_email_descending" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contacts_workspace_id_email_descending";
-- reverse: create index "contact_workspace_id_email_id" to table: "contacts"
DROP INDEX CONCURRENTLY IF EXISTS "contact_workspace_id_email_id";
