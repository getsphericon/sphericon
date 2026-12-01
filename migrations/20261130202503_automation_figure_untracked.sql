-- +goose Up
-- modify "automation_figures" table
ALTER TABLE "automation_figures" ADD COLUMN "untracked" bigint NOT NULL DEFAULT 0, ADD COLUMN "last_tracked_sent_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "automation_figures" table
ALTER TABLE "automation_figures" DROP COLUMN "last_tracked_sent_at", DROP COLUMN "untracked";
