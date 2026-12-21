-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "order_reconcile_from", DROP COLUMN "order_reconcile_until", DROP COLUMN "order_reconcile_cursor", ADD COLUMN "order_reconciliation" jsonb NULL;
-- modify "store_order_events" table
ALTER TABLE "store_order_events" ADD CONSTRAINT "store_order_events_contacts_identified_person" FOREIGN KEY ("workspace_id", "identified_contact") REFERENCES "contacts" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (identified_contact) NOT VALID;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP CONSTRAINT "store_order_events_contacts_identified_person";
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "order_reconciliation", ADD COLUMN "order_reconcile_cursor" character varying NULL, ADD COLUMN "order_reconcile_until" timestamptz NULL, ADD COLUMN "order_reconcile_from" timestamptz NULL;
