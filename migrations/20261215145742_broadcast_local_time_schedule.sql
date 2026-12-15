-- +goose Up
-- modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" ADD COLUMN "due_at" timestamptz NULL;
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "local_date" date NULL, ADD COLUMN "local_time" character varying(5) NULL, ADD COLUMN "first_due_at" timestamptz NULL, ADD COLUMN "last_due_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "last_due_at", DROP COLUMN "first_due_at", DROP COLUMN "local_time", DROP COLUMN "local_date";
-- reverse: modify "broadcast_recipients" table
ALTER TABLE "broadcast_recipients" DROP COLUMN "due_at";
