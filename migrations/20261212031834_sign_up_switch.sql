-- +goose Up
-- modify "instance_state" table
ALTER TABLE "instance_state" ADD COLUMN "sign_up" character varying NOT NULL DEFAULT 'mode_default';

-- +goose Down
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" DROP COLUMN "sign_up";
