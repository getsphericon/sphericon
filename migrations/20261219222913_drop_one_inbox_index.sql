-- +goose NO TRANSACTION
-- +goose Up
-- drop index "integrations_one_inbox_per_workspace" from table: "integrations"
DROP INDEX CONCURRENTLY IF EXISTS "integrations_one_inbox_per_workspace";

-- +goose Down
-- reverse: drop index "integrations_one_inbox_per_workspace" from table: "integrations"
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS "integrations_one_inbox_per_workspace" ON "integrations" ("workspace_id", "provider") WHERE (((provider)::text = 'inbox'::text) AND (discarded_at IS NULL));
