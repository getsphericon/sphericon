-- +goose Up
-- modify "idempotency_keys" table
ALTER TABLE "idempotency_keys" ADD COLUMN "generation" bigint NOT NULL DEFAULT 1, ADD COLUMN "leased_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- +goose Down
-- reverse: modify "idempotency_keys" table
ALTER TABLE "idempotency_keys" DROP COLUMN "leased_at", DROP COLUMN "generation";
