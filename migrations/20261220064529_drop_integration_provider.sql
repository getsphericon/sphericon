-- +goose Up
-- modify "integrations" table
ALTER TABLE "integrations" DROP COLUMN "provider";

-- +goose Down
-- reverse: modify "integrations" table
ALTER TABLE "integrations" ADD COLUMN "provider" character varying NOT NULL;
