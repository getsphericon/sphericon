-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "event_workspace_id_email_erasure" ON "events" ("workspace_id", "email") WHERE (email IS NOT NULL);
CREATE INDEX CONCURRENTLY "event_workspace_id_phone_erasure" ON "events" ("workspace_id", "phone") WHERE (phone IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "event_workspace_id_phone_erasure";
DROP INDEX CONCURRENTLY "event_workspace_id_email_erasure";
