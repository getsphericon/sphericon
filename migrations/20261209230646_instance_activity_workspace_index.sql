-- +goose NO TRANSACTION

-- +goose Up
-- create index "instancestate_activity_workspace_id" to table: "instance_state"
CREATE INDEX CONCURRENTLY "instancestate_activity_workspace_id" ON "instance_state" ("activity_workspace_id");

-- +goose Down
-- reverse: create index "instancestate_activity_workspace_id" to table: "instance_state"
DROP INDEX CONCURRENTLY "instancestate_activity_workspace_id";
