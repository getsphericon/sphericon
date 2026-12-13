-- +goose Up
-- A version carries its publication state, and its owner keeps whether it acts instead of pointers
-- at its live version and draft (ADR 0065). Dropping the pointers drops their keys and indexes with
-- them, and with them the one cycle of keys in the schema. No row of an earlier release is carried
-- (ADR 0200): every version starts as a draft, so a database with an owner of two versions or more
-- fails the one-draft index of the next migration; `mise run db:reset` is the remedy.
-- modify "automation_versions" table
ALTER TABLE "automation_versions" ADD COLUMN "publication_state" character varying NOT NULL DEFAULT 'draft';
-- modify "rule_versions" table
ALTER TABLE "rule_versions" ADD COLUMN "publication_state" character varying NOT NULL DEFAULT 'draft';
-- modify "automations" table
ALTER TABLE "automations" DROP COLUMN "status", DROP COLUMN "live_version_id", DROP COLUMN "draft_version_id", ADD COLUMN "activity_state" character varying NOT NULL DEFAULT 'inactive';
-- modify "rules" table
ALTER TABLE "rules" DROP COLUMN "status", DROP COLUMN "live_version_id", DROP COLUMN "draft_version_id", ADD COLUMN "activity_state" character varying NOT NULL DEFAULT 'inactive';

-- +goose Down
ALTER TABLE "rules" DROP COLUMN "activity_state", ADD COLUMN "draft_version_id" bigint NULL, ADD COLUMN "live_version_id" bigint NULL, ADD COLUMN "status" character varying NOT NULL DEFAULT 'inactive';
ALTER TABLE "automations" DROP COLUMN "activity_state", ADD COLUMN "draft_version_id" bigint NULL, ADD COLUMN "live_version_id" bigint NULL, ADD COLUMN "status" character varying NOT NULL DEFAULT 'inactive';
ALTER TABLE "rule_versions" DROP COLUMN "publication_state";
ALTER TABLE "automation_versions" DROP COLUMN "publication_state";
