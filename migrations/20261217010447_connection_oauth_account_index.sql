-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY "connections_active_external_account" ON "connections" ("provider_id", "external_account") WHERE ((discarded_at IS NULL) AND (external_account IS NOT NULL));

-- +goose Down
DROP INDEX CONCURRENTLY "connections_active_external_account";
