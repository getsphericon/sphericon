-- +goose NO TRANSACTION
-- +goose Up
-- create index "automation_runs_backlog" to table: "automation_runs"
CREATE INDEX CONCURRENTLY "automation_runs_backlog" ON "automation_runs" ("workspace_id", "queue_channel", "queue_integration_id", "queue_at", "id") WHERE ((queue_at IS NOT NULL) AND ((progress_state)::text = 'active'::text));

-- +goose Down
-- reverse: create index "automation_runs_backlog" to table: "automation_runs"
DROP INDEX CONCURRENTLY "automation_runs_backlog";
