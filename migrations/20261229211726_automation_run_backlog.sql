-- +goose Up
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD COLUMN "queue_at" timestamptz NULL, ADD COLUMN "queue_channel" character varying NULL, ADD COLUMN "queue_integration_id" bigint NULL, ADD COLUMN "queue_chain" jsonb NULL;

-- +goose Down
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP COLUMN "queue_chain", DROP COLUMN "queue_integration_id", DROP COLUMN "queue_channel", DROP COLUMN "queue_at";
