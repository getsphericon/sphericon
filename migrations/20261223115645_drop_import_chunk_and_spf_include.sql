-- +goose Up
-- modify "contact_imports" table
ALTER TABLE "contact_imports" DROP COLUMN "checkpoint_chunk";
-- modify "sending_domain_envelopes" table
ALTER TABLE "sending_domain_envelopes" DROP COLUMN "spf_include";
-- A new Major (8) whose floor is the last release of Major 7 (ADR 0033).
UPDATE "schema_state" SET "major" = 8, "floor" = 'v0.18.0' WHERE "id" = 1;

-- +goose Down
UPDATE "schema_state" SET "major" = 7, "floor" = 'v0.17.0' WHERE "id" = 1;
-- reverse: modify "sending_domain_envelopes" table
ALTER TABLE "sending_domain_envelopes" ADD COLUMN "spf_include" character varying NULL;
-- reverse: modify "contact_imports" table
ALTER TABLE "contact_imports" ADD COLUMN "checkpoint_chunk" bigint NOT NULL DEFAULT 0;
