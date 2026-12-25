-- +goose Up
-- modify "segment_erasures" table
ALTER TABLE "segment_erasures" ALTER COLUMN "segment_version" DROP NOT NULL, ALTER COLUMN "segment_id" DROP NOT NULL;

-- +goose Down
-- reverse: modify "segment_erasures" table
ALTER TABLE "segment_erasures" ALTER COLUMN "segment_id" SET NOT NULL, ALTER COLUMN "segment_version" SET NOT NULL;
