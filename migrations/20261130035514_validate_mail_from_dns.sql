-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "sending_domain_envelopes" VALIDATE CONSTRAINT "sending_domain_envelopes_mail_from_mx_status_check";
ALTER TABLE "sending_domain_envelopes" VALIDATE CONSTRAINT "sending_domain_envelopes_mail_from_spf_status_check";
ALTER TABLE "sending_domain_envelopes" VALIDATE CONSTRAINT "sending_domain_envelopes_dns_check";

-- +goose Down
-- The preceding migration removes the checks with their columns.
