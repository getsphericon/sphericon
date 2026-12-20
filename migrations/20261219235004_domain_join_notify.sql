-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "domain_join_notify" boolean NOT NULL DEFAULT false, ADD COLUMN "domain_join_opener_id" bigint NULL, ADD CONSTRAINT "workspaces_memberships_domain_join_opener" FOREIGN KEY ("domain_join_opener_id") REFERENCES "memberships" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP CONSTRAINT "workspaces_memberships_domain_join_opener", DROP COLUMN "domain_join_opener_id", DROP COLUMN "domain_join_notify";
