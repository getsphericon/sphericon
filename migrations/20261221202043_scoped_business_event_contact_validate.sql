-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "store_order_events" VALIDATE CONSTRAINT "store_order_events_contacts_identified_person";

-- +goose Down
-- Validation has no reverse.
SELECT 1;
