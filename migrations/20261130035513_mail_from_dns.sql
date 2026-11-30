-- +goose Up
-- Existing envelopes keep unknown DNS results until their next check. The runner bounds
-- the lock wait for this transaction. The next migration validates after it releases the lock.
ALTER TABLE "sending_domain_envelopes"
    ADD COLUMN "record_host" character varying NULL,
    ADD COLUMN "mx_exchanger" character varying NULL,
    ADD COLUMN "mail_from_mx_status" character varying NOT NULL DEFAULT 'unknown',
    ADD COLUMN "mail_from_spf_status" character varying NOT NULL DEFAULT 'unknown',
    ADD CONSTRAINT "sending_domain_envelopes_mail_from_mx_status_check" CHECK (mail_from_mx_status IN ('unknown', 'found', 'missing')) NOT VALID,
    ADD CONSTRAINT "sending_domain_envelopes_mail_from_spf_status_check" CHECK (mail_from_spf_status IN ('unknown', 'found', 'missing')) NOT VALID,
    ADD CONSTRAINT "sending_domain_envelopes_dns_check" CHECK (
        (record_host IS NULL AND mx_exchanger IS NULL AND mail_from_mx_status = 'unknown' AND mail_from_spf_status = 'unknown')
        OR (record_host IS NOT NULL AND mx_exchanger IS NOT NULL AND state <> 'unknown' AND (state <> 'custom' OR record_host = mail_from_domain))
    ) NOT VALID;

-- +goose Down
ALTER TABLE "sending_domain_envelopes"
    DROP COLUMN "mail_from_spf_status",
    DROP COLUMN "mail_from_mx_status",
    DROP COLUMN "mx_exchanger",
    DROP COLUMN "record_host";
