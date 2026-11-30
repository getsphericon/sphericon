-- +goose Up
-- Preserve a legacy address until its owner has copied it for re-entry in the new fields.
-- Take the lock required by DROP before checking, so a concurrent writer cannot pass the check.
LOCK TABLE "workspaces" IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM "workspaces" WHERE postal_address <> '') THEN
    RAISE EXCEPTION 'copy and clear free-text Workspace postal addresses before upgrading, then re-enter their fields (ADR 0183)';
  END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE "workspaces" DROP COLUMN "postal_address", ADD COLUMN "postal_country" character varying NULL, ADD COLUMN "postal_line1" character varying NULL, ADD COLUMN "postal_line2" character varying NULL, ADD COLUMN "postal_line3" character varying NULL, ADD COLUMN "postal_sublocality" character varying NULL, ADD COLUMN "postal_locality" character varying NULL, ADD COLUMN "postal_region" character varying NULL, ADD COLUMN "postal_postal_code" character varying NULL;
ALTER TABLE "workspaces" ADD CONSTRAINT "workspaces_postal_address_check" CHECK (((postal_country IS NOT NULL) AND (postal_line1 IS NOT NULL) AND (postal_line1 ~ '[^[:space:]]')) OR ((postal_country IS NULL) AND (postal_line1 IS NULL) AND (postal_line2 IS NULL) AND (postal_line3 IS NULL) AND (postal_sublocality IS NULL) AND (postal_locality IS NULL) AND (postal_region IS NULL) AND (postal_postal_code IS NULL))) NOT VALID;

-- +goose Down
ALTER TABLE "workspaces" DROP CONSTRAINT "workspaces_postal_address_check";
ALTER TABLE "workspaces" DROP COLUMN "postal_postal_code", DROP COLUMN "postal_region", DROP COLUMN "postal_locality", DROP COLUMN "postal_sublocality", DROP COLUMN "postal_line3", DROP COLUMN "postal_line2", DROP COLUMN "postal_line1", DROP COLUMN "postal_country", ADD COLUMN "postal_address" character varying NULL DEFAULT '';
