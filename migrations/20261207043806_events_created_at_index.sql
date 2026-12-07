-- +goose NO TRANSACTION
-- +goose Up
-- The hourly Mailbox provider lookup reads the delivery Events of every Workspace recorded in the
-- last few hours; Events are never deleted by age (ADR 0215), so it reads them by created_at.
CREATE INDEX CONCURRENTLY "event_created_at" ON "events" ("created_at");

-- +goose Down
DROP INDEX CONCURRENTLY "event_created_at";
