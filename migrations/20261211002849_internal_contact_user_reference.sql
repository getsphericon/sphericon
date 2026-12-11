-- +goose Up
-- An Internal Contact refers to its User by a foreign key that refuses the User's deletion (ADR
-- 0231). It has no subject_id, so the subject_id key is unique over every Contact of a Workspace
-- again (20261211002851). Until 1.0 a migration keeps no data of earlier releases (ADR 0200): a
-- Contact an earlier build projected from a User keeps its subject_id as an ordinary alias.
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "user_id" bigint NULL;
ALTER TABLE "contacts" ADD CONSTRAINT "contacts_users_internal_contacts" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;

-- +goose Down
ALTER TABLE "contacts" DROP CONSTRAINT "contacts_users_internal_contacts", DROP COLUMN "user_id";
