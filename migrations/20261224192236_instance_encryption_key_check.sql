-- +goose Up
-- modify "instance_state" table
ALTER TABLE "instance_state" ADD COLUMN "encryption_key_check" character varying NULL;

-- +goose Down
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" DROP COLUMN "encryption_key_check";
