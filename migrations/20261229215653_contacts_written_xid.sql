-- +goose Up
-- The Contacts take the write stamp (ADR 0417). pg_current_xact_id() is STABLE, so Postgres reads it
-- once, keeps it for the rows already there and rewrites nothing: they carry this migration's
-- transaction.
-- modify "contacts" table
-- squawk-ignore adding-field-with-default
ALTER TABLE "contacts" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT pg_current_xact_id();

-- +goose Down
-- reverse: modify "contacts" table
ALTER TABLE "contacts" DROP COLUMN "written_xid";
