-- +goose Up
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "reaction_suppressed" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "reaction_suppressed";
