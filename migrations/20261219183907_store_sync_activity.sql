-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "last_store_sync_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "last_store_sync_at";
