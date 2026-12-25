-- +goose Up
-- modify "business_event_deliveries" table
ALTER TABLE "business_event_deliveries" ADD COLUMN "notification_facts_encrypted" text NULL;

-- +goose Down
-- reverse: modify "business_event_deliveries" table
ALTER TABLE "business_event_deliveries" DROP COLUMN "notification_facts_encrypted";
