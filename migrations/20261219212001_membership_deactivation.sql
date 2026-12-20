-- +goose Up
-- modify "memberships" table
ALTER TABLE "memberships" ADD COLUMN "deactivated_at" timestamptz NULL, ADD COLUMN "deactivated_by" bigint NULL;

-- +goose Down
-- reverse: modify "memberships" table
ALTER TABLE "memberships" DROP COLUMN "deactivated_by", DROP COLUMN "deactivated_at";
