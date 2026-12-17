-- +goose Up
-- modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" ADD COLUMN "completion_deadline" timestamptz NULL;

-- +goose Down
-- reverse: modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" DROP COLUMN "completion_deadline";
