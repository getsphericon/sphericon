-- +goose Up
-- A Step or path id is a uuid column (automationstep.ID): every id was written as a UUID in its
-- lowercase text, which casts as it is.
-- modify "automation_figures" table
ALTER TABLE "automation_figures" ALTER COLUMN "step_id" TYPE uuid USING "step_id"::uuid;
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ALTER COLUMN "current_step_id" TYPE uuid USING "current_step_id"::uuid;
-- modify "automation_step_records" table
ALTER TABLE "automation_step_records" ALTER COLUMN "step_id" TYPE uuid USING "step_id"::uuid, ALTER COLUMN "path_id" TYPE uuid USING "path_id"::uuid, ALTER COLUMN "decided_path_id" TYPE uuid USING "decided_path_id"::uuid;
-- modify "events" table
ALTER TABLE "events" ALTER COLUMN "automation_step_id" TYPE uuid USING "automation_step_id"::uuid;
-- modify "orders" table
ALTER TABLE "orders" ALTER COLUMN "credited_step_id" TYPE uuid USING "credited_step_id"::uuid;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "automation_step_id" TYPE uuid USING "automation_step_id"::uuid;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "automation_step_id" TYPE character varying USING "automation_step_id"::text;
-- reverse: modify "orders" table
ALTER TABLE "orders" ALTER COLUMN "credited_step_id" TYPE character varying USING "credited_step_id"::text;
-- reverse: modify "events" table
ALTER TABLE "events" ALTER COLUMN "automation_step_id" TYPE character varying USING "automation_step_id"::text;
-- reverse: modify "automation_step_records" table
ALTER TABLE "automation_step_records" ALTER COLUMN "decided_path_id" TYPE character varying USING "decided_path_id"::text, ALTER COLUMN "path_id" TYPE character varying USING "path_id"::text, ALTER COLUMN "step_id" TYPE character varying USING "step_id"::text;
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" ALTER COLUMN "current_step_id" TYPE character varying USING "current_step_id"::text;
-- reverse: modify "automation_figures" table
ALTER TABLE "automation_figures" ALTER COLUMN "step_id" TYPE character varying USING "step_id"::text;
