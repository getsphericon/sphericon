-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "trackingattempt_workspace_id_e_bfc22a3e5ca7ca0da759d398c985ac8f" ON "tracking_attempts" ("workspace_id", "event_source_input_id", "created_at", "id") WHERE (event_source_input_id IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "trackingattempt_workspace_id_e_bfc22a3e5ca7ca0da759d398c985ac8f";
