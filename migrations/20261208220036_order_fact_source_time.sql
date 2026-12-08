-- +goose Up
-- modify "held_order_events" table
ALTER TABLE "held_order_events" ADD COLUMN "submicro_nanos" smallint NOT NULL DEFAULT 0;
-- modify "order_facts" table
ALTER TABLE "order_facts" ADD COLUMN "submicro_nanos" smallint NOT NULL DEFAULT 0;

-- +goose Down
-- reverse: modify "order_facts" table
ALTER TABLE "order_facts" DROP COLUMN "submicro_nanos";
-- reverse: modify "held_order_events" table
ALTER TABLE "held_order_events" DROP COLUMN "submicro_nanos";
