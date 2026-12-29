-- +goose Up
-- modify "schema_state" table
ALTER TABLE "schema_state" ADD COLUMN "migrated_by" character varying NULL;

-- +goose Down
-- reverse: modify "schema_state" table
ALTER TABLE "schema_state" DROP COLUMN "migrated_by";
