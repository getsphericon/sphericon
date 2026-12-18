-- +goose Up
-- modify "suppressions" table
ALTER TABLE "suppressions" ADD COLUMN "origin" character varying NULL;

-- +goose Down
-- reverse: modify "suppressions" table
ALTER TABLE "suppressions" DROP COLUMN "origin";
