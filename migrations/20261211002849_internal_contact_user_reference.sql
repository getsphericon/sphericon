-- +goose NO TRANSACTION
-- +goose Up
-- An Internal Contact refers to its User by a foreign key that refuses the User's deletion (ADR
-- 0231). It has no subject_id, so the subject_id key is unique over every Contact of a Workspace
-- again. Until 1.0 a migration keeps no data of earlier releases (ADR 0200): a Contact an earlier
-- build projected from a User keeps its subject_id as an ordinary alias.
DROP INDEX CONCURRENTLY IF EXISTS "events_instance_activity_subject_id";
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "user_id" bigint NULL;
ALTER TABLE "contacts" ADD CONSTRAINT "contacts_users_internal_contacts" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;
ALTER TABLE "contacts" VALIDATE CONSTRAINT "contacts_users_internal_contacts";
-- create index "contacts_user_id_workspace_id" to table: "contacts"
CREATE UNIQUE INDEX CONCURRENTLY "contacts_user_id_workspace_id" ON "contacts" ("user_id", "workspace_id");
-- Build the whole subject_id key before the partial one goes, so no moment is unprotected. A failed
-- concurrent build leaves an invalid index: drop it before a retry.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id_full" ON "contacts" ("subject_id", "workspace_id");
DROP INDEX CONCURRENTLY "contacts_subject_id_workspace_id";
ALTER INDEX "contacts_subject_id_workspace_id_full" RENAME TO "contacts_subject_id_workspace_id";
DROP INDEX CONCURRENTLY IF EXISTS "contacts_activity_user_id_workspace_id";
ALTER TABLE "contacts" DROP COLUMN "activity_user_id";

-- +goose Down
ALTER TABLE "contacts" ADD COLUMN "activity_user_id" bigint NULL;
CREATE UNIQUE INDEX CONCURRENTLY "contacts_activity_user_id_workspace_id" ON "contacts" ("activity_user_id", "workspace_id") WHERE (activity_user_id IS NOT NULL);
-- The old key is partial: build it beside the whole one, then drop the whole one.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id_partial" ON "contacts" ("subject_id", "workspace_id") WHERE (activity_user_id IS NULL);
DROP INDEX CONCURRENTLY "contacts_subject_id_workspace_id";
ALTER INDEX "contacts_subject_id_workspace_id_partial" RENAME TO "contacts_subject_id_workspace_id";
DROP INDEX CONCURRENTLY IF EXISTS "contacts_user_id_workspace_id";
ALTER TABLE "contacts" DROP CONSTRAINT "contacts_users_internal_contacts", DROP COLUMN "user_id";
CREATE INDEX CONCURRENTLY "events_instance_activity_subject_id" ON "events" ("subject_id") WHERE starts_with((action)::text, 'instance_activity.'::text);
