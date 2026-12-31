-- +goose NO TRANSACTION

-- +goose Up
-- create index "adspend_workspace_id_connection_id" to table: "ad_spend"
CREATE INDEX CONCURRENTLY "adspend_workspace_id_connection_id" ON "ad_spend" ("workspace_id", "connection_id");
ALTER TABLE "ad_spend" VALIDATE CONSTRAINT "ad_spend_connections_ad_spend";

-- +goose Down
-- A validated key stays valid: the down of 20261231083500_ad_spend_readings.sql drops it.
-- reverse: create index "adspend_workspace_id_connection_id" to table: "ad_spend"
DROP INDEX CONCURRENTLY IF EXISTS "adspend_workspace_id_connection_id";
