-- +goose Up
-- modify "orders" table: an Automation's credit carries the clicked message's version and Step id
-- (ADR 0191); the check NOT VALID, validated by the next migration. The diff engine does not compare
-- a check's expression, so this one is written by hand.
ALTER TABLE "orders" DROP CONSTRAINT "orders_credited_step_check", ADD CONSTRAINT "orders_credited_step_check" CHECK (((credited_version_id IS NULL) = (automation_id IS NULL)) AND ((credited_step_id IS NULL) = (automation_id IS NULL))) NOT VALID;

-- +goose Down
ALTER TABLE "orders" DROP CONSTRAINT "orders_credited_step_check", ADD CONSTRAINT "orders_credited_step_check" CHECK (((credited_version_id IS NULL) = (credited_step_id IS NULL)) AND ((credited_version_id IS NULL) OR (automation_id IS NOT NULL))) NOT VALID;
