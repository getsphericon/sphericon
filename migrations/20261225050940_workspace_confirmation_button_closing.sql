-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "confirmation_button_label" character varying NULL, ADD COLUMN "confirmation_closing" character varying NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "confirmation_closing", DROP COLUMN "confirmation_button_label";
