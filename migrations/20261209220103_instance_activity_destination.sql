-- +goose Up
-- The singleton has at most one row, and the new column is NULL on that row.
-- squawk-ignore adding-foreign-key-constraint, constraint-missing-not-valid
ALTER TABLE "instance_state" ADD COLUMN "activity_workspace_id" bigint NULL, ADD CONSTRAINT "instance_state_workspaces_activity_workspace" FOREIGN KEY ("activity_workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE SET NULL;

-- +goose Down
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" DROP CONSTRAINT "instance_state_workspaces_activity_workspace", DROP COLUMN "activity_workspace_id";
