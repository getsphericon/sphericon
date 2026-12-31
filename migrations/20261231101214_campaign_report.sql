-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "ad_window_days" bigint NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "ad_window_days";
