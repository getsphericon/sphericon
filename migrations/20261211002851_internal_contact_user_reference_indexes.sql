-- +goose NO TRANSACTION
-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS "events_instance_activity_subject_id";
-- create index "contacts_user_id_workspace_id" to table: "contacts"
CREATE UNIQUE INDEX CONCURRENTLY "contacts_user_id_workspace_id" ON "contacts" ("user_id", "workspace_id");
-- Build the whole subject_id key before the partial one goes, so no moment is unprotected. A failed
-- concurrent build leaves an invalid index: drop it before a retry.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id_full" ON "contacts" ("subject_id", "workspace_id");
DROP INDEX CONCURRENTLY "contacts_subject_id_workspace_id";
DROP INDEX CONCURRENTLY IF EXISTS "contacts_activity_user_id_workspace_id";

-- +goose Down
CREATE UNIQUE INDEX CONCURRENTLY "contacts_activity_user_id_workspace_id" ON "contacts" ("activity_user_id", "workspace_id") WHERE (activity_user_id IS NOT NULL);
-- The old key is partial: build it beside the whole one, then drop the whole one.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id" ON "contacts" ("subject_id", "workspace_id") WHERE (activity_user_id IS NULL);
DROP INDEX CONCURRENTLY "contacts_subject_id_workspace_id_full";
DROP INDEX CONCURRENTLY IF EXISTS "contacts_user_id_workspace_id";
CREATE INDEX CONCURRENTLY "events_instance_activity_subject_id" ON "events" ("subject_id") WHERE starts_with((action)::text, 'instance_activity.'::text);
