-- +goose Up
-- modify "memberships" table
ALTER TABLE "memberships" ADD COLUMN "deactivated_at" timestamptz NULL, ADD COLUMN "deactivated_by" bigint NULL, ADD CONSTRAINT "memberships_users_deactivator" FOREIGN KEY ("deactivated_by") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "memberships" table
ALTER TABLE "memberships" DROP CONSTRAINT "memberships_users_deactivator", DROP COLUMN "deactivated_by", DROP COLUMN "deactivated_at";
