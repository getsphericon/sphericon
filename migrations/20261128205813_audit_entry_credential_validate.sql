-- +goose NO TRANSACTION
-- +goose Up
-- Validates the credential checks the previous migration added NOT VALID.
ALTER TABLE "audit_entries" VALIDATE CONSTRAINT "audit_entries_credential_kind_check";
ALTER TABLE "audit_entries" VALIDATE CONSTRAINT "audit_entries_credential_check";

-- +goose Down
