-- +goose Up
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "anonymized" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "anonymized";
