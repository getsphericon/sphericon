-- +goose Up
-- v0.15.0 put these columns into the init migration, which a database of an earlier release has already
-- applied, so an upgraded database never got them. IF [NOT] EXISTS: a database v0.15.0 created has this
-- shape from its init, and nothing changes there.
-- modify "integrations" table
ALTER TABLE "integrations" ADD COLUMN IF NOT EXISTS "inbound_adapter" character varying NULL, ADD COLUMN IF NOT EXISTS "inbound_form" character varying NULL, ADD COLUMN IF NOT EXISTS "inbound_settings_encrypted" character varying NULL, DROP COLUMN IF EXISTS "preset", DROP COLUMN IF EXISTS "params_encrypted";

-- +goose Down
-- no reverse: the init migration of this release already has the columns
SELECT 1;
