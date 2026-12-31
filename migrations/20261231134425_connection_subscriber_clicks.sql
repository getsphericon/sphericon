-- +goose Up
-- modify "connection_subscribers" table
ALTER TABLE "connection_subscribers" ADD COLUMN "email_proven_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "connection_subscribers" table
ALTER TABLE "connection_subscribers" DROP COLUMN "email_proven_at";
