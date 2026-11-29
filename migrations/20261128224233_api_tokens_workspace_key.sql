-- +goose NO TRANSACTION
-- +goose Up
-- The (workspace_id, id) key of api_tokens, which the next migration's author table references with a
-- composite key (ADR 0017, ADR 0132). Built concurrently on the live table.
-- create index "api_tokens_workspace_id_id" to table: "api_tokens"
CREATE UNIQUE INDEX CONCURRENTLY "api_tokens_workspace_id_id" ON "api_tokens" ("workspace_id", "id");

-- +goose Down
-- reverse: create index "api_tokens_workspace_id_id" to table: "api_tokens"
DROP INDEX CONCURRENTLY "api_tokens_workspace_id_id";
