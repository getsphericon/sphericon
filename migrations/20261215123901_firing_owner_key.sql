-- +goose Up
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ADD CONSTRAINT "automation_runs_firing_id_owner" FOREIGN KEY ("workspace_id", "contact_id", "firing_id") REFERENCES "rule_firings" ("workspace_id", "contact_id", "id") ON UPDATE CASCADE ON DELETE SET NULL (firing_id) NOT VALID;

-- +goose Down
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" DROP CONSTRAINT "automation_runs_firing_id_owner";
