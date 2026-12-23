-- +goose Up
-- modify "connection_sync_runs" table
ALTER TABLE "connection_sync_runs" ADD COLUMN "skipped_record_id" character varying NULL, ADD COLUMN "skip_reason" character varying NULL;

-- +goose Down
-- reverse: modify "connection_sync_runs" table
ALTER TABLE "connection_sync_runs" DROP COLUMN "skip_reason", DROP COLUMN "skipped_record_id";
