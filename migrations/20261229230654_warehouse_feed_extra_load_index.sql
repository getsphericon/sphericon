-- +goose NO TRANSACTION
-- +goose Up
-- The build blocks no write. A run that stopped half way is run again from the top: the build first drops
-- what is left of itself, an invalid index included.
-- create index "warehousefeedtable_extra_load_at" to table: "warehouse_feed_tables"
DROP INDEX CONCURRENTLY IF EXISTS "warehousefeedtable_extra_load_at";
CREATE INDEX CONCURRENTLY "warehousefeedtable_extra_load_at" ON "warehouse_feed_tables" ("extra_load_at") WHERE (extra_load_at IS NOT NULL);

-- +goose Down
-- reverse: create index "warehousefeedtable_extra_load_at" to table: "warehouse_feed_tables"
DROP INDEX CONCURRENTLY IF EXISTS "warehousefeedtable_extra_load_at";
