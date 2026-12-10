-- +goose Up
-- modify "staff_members" table
ALTER TABLE "staff_members" ADD COLUMN "disabled_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "staff_members" table
ALTER TABLE "staff_members" DROP COLUMN "disabled_at";
