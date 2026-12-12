-- +goose Up
-- modify "instance_state" table
ALTER TABLE "instance_state" ADD COLUMN "sign_up_open" boolean NULL;

-- +goose Down
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" DROP COLUMN "sign_up_open";
