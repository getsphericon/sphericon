-- +goose Up
-- A grandfathered Confirmation was the switch's own assertion, never a person's consent, and the
-- provenance is gone. Where a consent is still required it never stood: turning confirmed opt-in on left
-- out every Contact a Data source brought. It goes first: no index leads with the provenance, so the scan
-- of "confirmations" must not run under the lock the change of "workspaces" takes.
DELETE FROM "confirmations" WHERE "provenance" = 'grandfathered';
-- modify "workspaces" table
ALTER TABLE "workspaces" ALTER COLUMN "require_confirmed_opt_in" DROP NOT NULL, ALTER COLUMN "require_confirmed_opt_in" DROP DEFAULT, ADD COLUMN "require_verified_address" boolean NOT NULL DEFAULT false;
-- ADR 0428 puts the verified address rule in the place of confirmed opt-in: a Workspace that had it on
-- has the rule on, so nobody it held back is mailed by the upgrade. No address becomes verified by it.
UPDATE "workspaces" SET "require_verified_address" = true WHERE "require_confirmed_opt_in";

-- +goose Down
-- Confirmed opt-in takes the value the rule has now, which a person may have changed since. The
-- grandfathered Confirmations are not put back: the old code records them only when the policy goes from
-- off to on, so a Workspace that has it on holds those Contacts back until it is turned off and on again.
UPDATE "workspaces" SET "require_confirmed_opt_in" = "require_verified_address";
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" DROP COLUMN "require_verified_address", ALTER COLUMN "require_confirmed_opt_in" SET NOT NULL, ALTER COLUMN "require_confirmed_opt_in" SET DEFAULT false;
