-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "grant_operation" character varying NULL, ADD COLUMN "grant_lease_ends_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "grant_lease_ends_at", DROP COLUMN "grant_operation";
