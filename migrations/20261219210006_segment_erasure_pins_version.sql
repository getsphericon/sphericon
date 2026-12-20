-- +goose Up
-- modify "segment_erasures" table
ALTER TABLE "segment_erasures" ADD COLUMN "segment_version" bigint NOT NULL DEFAULT 1;
-- the default only fills the existing rows with version 1, the only version a Segment had (ADR 0316)
ALTER TABLE "segment_erasures" ALTER COLUMN "segment_version" DROP DEFAULT, DROP COLUMN "condition";

-- +goose Down
-- reverse: modify "segment_erasures" table
ALTER TABLE "segment_erasures" DROP COLUMN "segment_version", ADD COLUMN "condition" jsonb NOT NULL;
