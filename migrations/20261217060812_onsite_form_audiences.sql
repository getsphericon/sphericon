-- +goose Up
-- modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" ADD COLUMN "segment_id" bigint NULL, ADD COLUMN "audience_condition" jsonb NULL;

-- +goose Down
-- reverse: modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" DROP COLUMN "audience_condition", DROP COLUMN "segment_id";
