-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "orders" VALIDATE CONSTRAINT "orders_credited_step_check";
ALTER TABLE "orders" VALIDATE CONSTRAINT "orders_automation_versions_credited_version";
-- create index "order_workspace_id_credited_version_id_credited_step_id" to table: "orders"
CREATE INDEX CONCURRENTLY "order_workspace_id_credited_version_id_credited_step_id" ON "orders" ("workspace_id", "credited_version_id", "credited_step_id");

-- +goose Down
DROP INDEX CONCURRENTLY "order_workspace_id_credited_version_id_credited_step_id";
