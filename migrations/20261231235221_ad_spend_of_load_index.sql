-- +goose NO TRANSACTION

-- +goose Up
-- create index "ad_spend_of_load" to table: "ad_spend"
CREATE INDEX CONCURRENTLY "ad_spend_of_load" ON "ad_spend" ("workspace_id", "ad_spend_load_id", "replaced_earlier") WHERE (ad_spend_load_id IS NOT NULL);
ALTER TABLE "ad_spend" VALIDATE CONSTRAINT "ad_spend_ad_spend_loads_rows";

-- +goose Down
-- A validated key stays valid: the down of 20261231235220_ad_spend_loads.sql drops it.
-- reverse: create index "ad_spend_of_load" to table: "ad_spend"
DROP INDEX CONCURRENTLY IF EXISTS "ad_spend_of_load";
