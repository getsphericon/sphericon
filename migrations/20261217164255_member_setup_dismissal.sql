-- +goose Up
-- modify "memberships" table
ALTER TABLE "memberships" ADD COLUMN "setup_dismissed_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "memberships" table
ALTER TABLE "memberships" DROP COLUMN "setup_dismissed_at";
