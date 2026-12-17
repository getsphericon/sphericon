-- +goose Up
-- modify "connections" table
ALTER TABLE "connections" ADD COLUMN "managed" boolean NOT NULL DEFAULT false, ADD COLUMN "can_change_authorization" boolean NOT NULL DEFAULT true, ADD COLUMN "can_set_pause" boolean NOT NULL DEFAULT true, ADD COLUMN "can_delete" boolean NOT NULL DEFAULT true;
-- The constant defaults classify existing Connections. New Connections set their controls explicitly.
ALTER TABLE "connections" ALTER COLUMN "managed" DROP DEFAULT, ALTER COLUMN "can_change_authorization" DROP DEFAULT, ALTER COLUMN "can_set_pause" DROP DEFAULT, ALTER COLUMN "can_delete" DROP DEFAULT;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "accepted_connection_id" bigint NULL, ADD COLUMN "accepted_connection_managed" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "accepted_connection_managed", DROP COLUMN "accepted_connection_id";
-- reverse: modify "connections" table
ALTER TABLE "connections" DROP COLUMN "can_delete", DROP COLUMN "can_set_pause", DROP COLUMN "can_change_authorization", DROP COLUMN "managed";
