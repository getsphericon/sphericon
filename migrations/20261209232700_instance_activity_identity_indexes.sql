-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS "contacts_activity_user_id_workspace_id" ON "contacts" ("activity_user_id", "workspace_id") WHERE (activity_user_id IS NOT NULL);
CREATE INDEX CONCURRENTLY IF NOT EXISTS "events_instance_activity_subject_id" ON "events" ("subject_id") WHERE starts_with((action)::text, 'instance_activity.'::text);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS "events_instance_activity_subject_id";
DROP INDEX CONCURRENTLY IF EXISTS "contacts_activity_user_id_workspace_id";
