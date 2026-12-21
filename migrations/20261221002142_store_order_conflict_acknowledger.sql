-- +goose Up
-- modify "store_order_events" table
ALTER TABLE "store_order_events" ADD COLUMN "conflict_acknowledged_by" bigint NULL, ADD CONSTRAINT "store_order_events_users_conflict_acknowledger" FOREIGN KEY ("conflict_acknowledged_by") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "store_order_events" table
ALTER TABLE "store_order_events" DROP CONSTRAINT "store_order_events_users_conflict_acknowledger", DROP COLUMN "conflict_acknowledged_by";
