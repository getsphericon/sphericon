-- +goose NO TRANSACTION
-- +goose Up
-- create index "storeorderevent_conflict_acknowledged_by" to table: "store_order_events"
CREATE INDEX CONCURRENTLY "storeorderevent_conflict_acknowledged_by" ON "store_order_events" ("conflict_acknowledged_by");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "store_order_events" VALIDATE CONSTRAINT "store_order_events_users_conflict_acknowledger";

-- +goose Down
-- reverse: create index "storeorderevent_conflict_acknowledged_by" to table: "store_order_events"
DROP INDEX CONCURRENTLY "storeorderevent_conflict_acknowledged_by";
-- validation has no reverse
SELECT 1;
