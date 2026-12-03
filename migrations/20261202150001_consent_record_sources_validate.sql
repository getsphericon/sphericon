-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "consent_records" VALIDATE CONSTRAINT "consent_records_source_check";

-- +goose Down
