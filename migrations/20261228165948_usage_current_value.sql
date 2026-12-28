-- +goose Up
-- modify "usages" table
ALTER TABLE "usages" ADD COLUMN "current_value" bigint NULL;

-- +goose Down
-- reverse: modify "usages" table
ALTER TABLE "usages" DROP COLUMN "current_value";
