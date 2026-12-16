-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "marketing_email_armed_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "marketing_email_armed_at";
