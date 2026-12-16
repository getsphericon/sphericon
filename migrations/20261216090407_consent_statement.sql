-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "consent_stated_at" timestamptz NULL, ADD COLUMN "consent_stated_by" bigint NULL, ADD CONSTRAINT "workspaces_users_consent_stater" FOREIGN KEY ("consent_stated_by") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP CONSTRAINT "workspaces_users_consent_stater", DROP COLUMN "consent_stated_by", DROP COLUMN "consent_stated_at";
