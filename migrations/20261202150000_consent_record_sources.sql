-- +goose Up
-- A Consent record is made at sign-up, at the provider screen, on an Invitation or in account
-- settings (ADR 0062): no new version of a Sign-up item asks a User again, so the re-acceptance
-- source goes. The check is replaced NOT VALID; the next migration validates it.
ALTER TABLE "consent_records"
    DROP CONSTRAINT "consent_records_source_check",
    ADD CONSTRAINT "consent_records_source_check" CHECK (source IN ('sign_up_form', 'provider_screen', 'invitation', 'account_settings')) NOT VALID;

-- +goose Down
ALTER TABLE "consent_records"
    DROP CONSTRAINT "consent_records_source_check",
    ADD CONSTRAINT "consent_records_source_check" CHECK (source IN ('sign_up_form', 'provider_screen', 'invitation', 're_acceptance', 'account_settings')) NOT VALID;
