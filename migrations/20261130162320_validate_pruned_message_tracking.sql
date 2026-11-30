-- +goose NO TRANSACTION
-- +goose Up
-- Validate separately so recording Events can continue while PostgreSQL scans the table.
ALTER TABLE "events" VALIDATE CONSTRAINT "events_pruned_message_tracking_check";

-- +goose Down
