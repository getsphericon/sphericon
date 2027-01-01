-- +goose Up
-- modify "workspace_standing" table
ALTER TABLE "workspace_standing" ADD COLUMN "visitors_deleted_up_to" timestamptz NULL;
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "visitor_retention" character varying NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "visitor_retention";
-- reverse: modify "workspace_standing" table
ALTER TABLE "workspace_standing" DROP COLUMN "visitors_deleted_up_to";
