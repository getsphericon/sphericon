-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "contact_sources_first_occurred_at" ON "contact_sources" ("workspace_id", "occurred_at") WHERE ("position")::text = 'first'::text;

-- +goose Down
DROP INDEX CONCURRENTLY "contact_sources_first_occurred_at";
