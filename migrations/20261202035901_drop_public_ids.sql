-- +goose Up
-- modify "instance_state" table
ALTER TABLE "instance_state" DROP COLUMN "id_key";
-- modify "workspaces" table
ALTER TABLE "workspaces" DROP CONSTRAINT "workspaces_public_id_max_length_check", DROP CONSTRAINT "workspaces_public_id_min_length_check", DROP COLUMN "public_id";

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "public_id" character varying NOT NULL, ADD CONSTRAINT "workspaces_public_id_min_length_check" CHECK (char_length((public_id)::text) >= 8), ADD CONSTRAINT "workspaces_public_id_max_length_check" CHECK (char_length((public_id)::text) <= 8);
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" ADD COLUMN "id_key" bytea NOT NULL;
