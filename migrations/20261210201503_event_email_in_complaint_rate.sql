-- +goose Up
-- modify "events" table
ALTER TABLE "events" ADD COLUMN "email_in_complaint_rate" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" DROP COLUMN "email_in_complaint_rate";
