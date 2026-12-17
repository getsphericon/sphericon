-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "require_tracker_consent" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "require_tracker_consent";
