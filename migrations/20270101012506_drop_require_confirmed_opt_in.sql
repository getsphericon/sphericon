-- +goose Up
-- An Instance rolled back to the release before the verified address rule, whose confirmed opt-in was turned on
-- there, and upgraded again has Confirmations of the provenance that is gone. They are deleted as its migration
-- did, before the change of "workspaces" takes its lock.
DELETE FROM "confirmations" WHERE "provenance" = 'grandfathered';
-- modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "require_confirmed_opt_in";

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" ADD COLUMN "require_confirmed_opt_in" boolean NULL;
