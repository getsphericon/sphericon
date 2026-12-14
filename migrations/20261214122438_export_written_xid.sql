-- +goose Up
-- modify "audit_entries" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "audit_entries" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "audit_entries" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();
-- modify "contacts" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "contacts" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "contacts" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();
-- modify "erasures" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "erasures" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "erasures" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();
-- modify "events" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "events" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "events" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();
-- modify "outbound_messages" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "outbound_messages" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "outbound_messages" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();
-- modify "removals" table: the transaction that last wrote a row (ADR 0251). The column is added with a constant default, which Postgres keeps in the catalog without rewriting the table, and the default is then swapped for the one new rows take
ALTER TABLE "removals" ADD COLUMN "written_xid" xid8 NOT NULL DEFAULT '0';
ALTER TABLE "removals" ALTER COLUMN "written_xid" SET DEFAULT pg_current_xact_id();

-- +goose Down
ALTER TABLE "audit_entries" DROP COLUMN "written_xid";
ALTER TABLE "contacts" DROP COLUMN "written_xid";
ALTER TABLE "erasures" DROP COLUMN "written_xid";
ALTER TABLE "events" DROP COLUMN "written_xid";
ALTER TABLE "outbound_messages" DROP COLUMN "written_xid";
ALTER TABLE "removals" DROP COLUMN "written_xid";
