-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "discarded_at" timestamptz NULL, ADD COLUMN "paused" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "paused", DROP COLUMN "discarded_at";
