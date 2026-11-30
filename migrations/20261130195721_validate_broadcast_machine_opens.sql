-- +goose NO TRANSACTION
-- +goose Up
-- Validated apart, so sending and recording Events go on while PostgreSQL scans the tables.
ALTER TABLE "broadcasts" VALIDATE CONSTRAINT "broadcasts_sending_started_at_check";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_pruned_message_tracking_check";

-- +goose Down
