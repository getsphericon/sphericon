-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "consent_stated_at" timestamptz NULL, ADD COLUMN "consent_stated_by" bigint NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "consent_stated_by", DROP COLUMN "consent_stated_at";
