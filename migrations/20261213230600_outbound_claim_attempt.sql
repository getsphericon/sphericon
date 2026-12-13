-- +goose Up
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "attempt" bigint NOT NULL DEFAULT 1, ADD COLUMN "lease_ends_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "lease_ends_at", DROP COLUMN "attempt";
