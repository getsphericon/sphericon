-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY "holds_workspace_key_setter" ON "holds" ("workspace_id", "key", "staff_member_id") NULLS NOT DISTINCT;
DROP INDEX CONCURRENTLY "holds_workspace_id_key";

-- +goose Down
CREATE UNIQUE INDEX CONCURRENTLY "holds_workspace_id_key" ON "holds" ("workspace_id", "key");
DROP INDEX CONCURRENTLY "holds_workspace_key_setter";
