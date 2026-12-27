-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "subject", DROP COLUMN "preview_text", DROP COLUMN "style", DROP COLUMN "from_name", DROP COLUMN "text", DROP COLUMN "image_url", DROP COLUMN "buttons", DROP COLUMN "link_preview", DROP COLUMN "unsubscribe_button", DROP COLUMN "link_tracking", DROP COLUMN "body", DROP COLUMN "doc";
-- modify "connection_limiters" table
ALTER TABLE "connection_limiters" DROP COLUMN "day_tokens";
-- modify "connections" table
ALTER TABLE "connections" DROP COLUMN "last_store_sync_at", DROP COLUMN "grant_operation", DROP COLUMN "grant_lease_ends_at";
-- modify "order_facts" table
ALTER TABLE "order_facts" DROP COLUMN "amount";
-- modify "order_movements" table
ALTER TABLE "order_movements" DROP COLUMN "amount";
-- modify "send_cap_limiters" table
ALTER TABLE "send_cap_limiters" DROP COLUMN "day_tokens", DROP COLUMN "refilled_at";
-- A new Major (9) whose floor is the last release of Major 8 (ADR 0033).
UPDATE "schema_state" SET "major" = 9, "floor" = 'v0.25.0' WHERE "id" = 1;

-- +goose Down
UPDATE "schema_state" SET "major" = 8, "floor" = 'v0.18.0' WHERE "id" = 1;
-- reverse: modify "send_cap_limiters" table
ALTER TABLE "send_cap_limiters" ADD COLUMN "refilled_at" timestamptz NULL, ADD COLUMN "day_tokens" double precision NULL;
-- reverse: modify "order_movements" table
ALTER TABLE "order_movements" ADD COLUMN "amount" bigint NULL;
-- reverse: modify "order_facts" table
ALTER TABLE "order_facts" ADD COLUMN "amount" bigint NULL;
-- reverse: modify "connections" table
ALTER TABLE "connections" ADD COLUMN "grant_lease_ends_at" timestamptz NULL, ADD COLUMN "grant_operation" character varying NULL, ADD COLUMN "last_store_sync_at" timestamptz NULL;
-- reverse: modify "connection_limiters" table
ALTER TABLE "connection_limiters" ADD COLUMN "day_tokens" double precision NULL;
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "doc" jsonb NULL, ADD COLUMN "body" character varying NULL, ADD COLUMN "link_tracking" boolean NULL, ADD COLUMN "unsubscribe_button" character varying NULL, ADD COLUMN "link_preview" boolean NULL, ADD COLUMN "buttons" jsonb NULL, ADD COLUMN "image_url" character varying NULL, ADD COLUMN "text" character varying NULL, ADD COLUMN "from_name" character varying NULL, ADD COLUMN "style" jsonb NULL, ADD COLUMN "preview_text" character varying NULL, ADD COLUMN "subject" character varying NULL;
