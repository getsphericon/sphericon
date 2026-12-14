-- +goose NO TRANSACTION
-- +goose Up
-- validate the owner keys the previous migration added NOT VALID
ALTER TABLE "automation_runs" VALIDATE CONSTRAINT "automation_runs_version_id_owner";
ALTER TABLE "rule_firings" VALIDATE CONSTRAINT "rule_firings_version_id_owner";

-- +goose Down
-- validation has no reverse
SELECT 1;
