-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "segment_version" bigint NULL;
-- an armed Broadcast held a copy of its Segment's Condition: it pins version 1, which every Segment has (ADR 0316)
UPDATE "broadcasts" SET "segment_version" = 1 WHERE "condition" IS NOT NULL AND "segment_id" IS NOT NULL;
-- drop the copy
ALTER TABLE "broadcasts" DROP COLUMN "condition";

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "segment_version", ADD COLUMN "condition" jsonb NULL;
