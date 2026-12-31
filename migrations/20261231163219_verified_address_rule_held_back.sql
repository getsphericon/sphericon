-- +goose Up
-- modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "verified_address_rule_held_back_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "verified_address_rule_held_back_at";
