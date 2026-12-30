-- +goose Up
-- modify "broadcast_variants" table
ALTER TABLE "broadcast_variants" ADD COLUMN "won_at" timestamptz NULL;
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "test_share" bigint NULL, ADD COLUMN "winner_metric" character varying NULL, ADD COLUMN "test_duration" bigint NULL, ADD COLUMN "test_ends_at" timestamptz NULL;
-- modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" ADD COLUMN "in_test" boolean NOT NULL DEFAULT false, ADD COLUMN "variant_id" bigint NULL;

-- +goose Down
-- reverse: modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" DROP COLUMN "variant_id", DROP COLUMN "in_test";
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "test_ends_at", DROP COLUMN "test_duration", DROP COLUMN "winner_metric", DROP COLUMN "test_share";
-- reverse: modify "broadcast_variants" table
ALTER TABLE "broadcast_variants" DROP COLUMN "won_at";
