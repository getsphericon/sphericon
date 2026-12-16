-- +goose Up
-- modify "automations" table
ALTER TABLE "automations" ADD COLUMN "public_name" character varying NULL;

-- +goose Down
-- reverse: modify "automations" table
ALTER TABLE "automations" DROP COLUMN "public_name";
