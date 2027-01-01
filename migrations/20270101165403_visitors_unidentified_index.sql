-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "visitors_unidentified_last_seen_at" ON "visitors" ("workspace_id", "last_seen_at") WHERE (contact_id IS NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "visitors_unidentified_last_seen_at";
