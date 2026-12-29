-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: the build first drops what is left of itself,
-- an invalid index included.
-- create index "webhook_deliveries_waiting" to table: "webhook_deliveries"
DROP INDEX CONCURRENTLY IF EXISTS "webhook_deliveries_waiting";
CREATE INDEX CONCURRENTLY "webhook_deliveries_waiting" ON "webhook_deliveries" ("workspace_id", "webhook_endpoint_id", "wait_state", "created_at", "id") WHERE (wait_state IS NOT NULL);

-- +goose Down
-- reverse: create index "webhook_deliveries_waiting" to table: "webhook_deliveries"
DROP INDEX CONCURRENTLY IF EXISTS "webhook_deliveries_waiting";
