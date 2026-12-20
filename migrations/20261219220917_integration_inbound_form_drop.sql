-- +goose Up
-- modify "integrations" table
ALTER TABLE "integrations" DROP COLUMN "inbound_form";

-- +goose Down
-- reverse: modify "integrations" table
ALTER TABLE "integrations" ADD COLUMN "inbound_form" character varying NULL;
