-- +goose Up
-- modify "orders" table: the columns, and their checks NOT VALID, validated by the next migration
ALTER TABLE "orders" ADD COLUMN "credited_step_id" character varying NULL, ADD COLUMN "credited_version_id" bigint NULL;
ALTER TABLE "orders" ADD CONSTRAINT "orders_credited_step_check" CHECK (((credited_version_id IS NULL) = (credited_step_id IS NULL)) AND ((credited_version_id IS NULL) OR (automation_id IS NOT NULL))) NOT VALID;
ALTER TABLE "orders" ADD CONSTRAINT "orders_automation_versions_credited_version" FOREIGN KEY ("workspace_id", "credited_version_id") REFERENCES "automation_versions" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
ALTER TABLE "orders" DROP CONSTRAINT "orders_automation_versions_credited_version", DROP COLUMN "credited_version_id", DROP COLUMN "credited_step_id", DROP CONSTRAINT "orders_credited_step_check";
