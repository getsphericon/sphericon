-- +goose Up
-- modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" ADD COLUMN "segment_version" bigint NULL;
-- A form that copied a Segment's Condition pins the Segment's first version (ADR 0316).
UPDATE "onsite_form_versions" SET "segment_version" = 1 WHERE "audience_condition" IS NOT NULL;
ALTER TABLE "onsite_form_versions" DROP COLUMN "audience_condition";

-- +goose Down
-- reverse: modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" DROP COLUMN "segment_version", ADD COLUMN "audience_condition" jsonb NULL;
