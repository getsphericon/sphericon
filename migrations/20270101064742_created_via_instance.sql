-- +goose Up
-- `instance` left Created via (ADR 0231): a value outside the set cannot be read, so the Contacts that hold it
-- are a Data source's, as a User's new Contact is now. Each row changed moves its revision and its write stamp,
-- as every write of the row does (ADR 0119, ADR 0417).
UPDATE "contacts"
SET "source" = 'data_source', "revision" = "revision" + 1, "updated_at" = now(), "written_xid" = pg_current_xact_id()
WHERE "source" = 'instance';

-- The User's edge to their Contacts changed its name. The key itself is the same, so it is renamed in place: a
-- drop and an add would check every row again under the table's lock.
ALTER TABLE "contacts" RENAME CONSTRAINT "contacts_users_internal_contacts" TO "contacts_users_contacts";

-- +goose Down
-- Which Contacts held `instance` is not kept.
ALTER TABLE "contacts" RENAME CONSTRAINT "contacts_users_contacts" TO "contacts_users_internal_contacts";
