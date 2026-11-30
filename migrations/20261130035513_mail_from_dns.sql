-- +goose Up
-- DNS checks start as unknown until the next envelope read. The following migration
-- validates each check after this transaction releases its lock.
ALTER TABLE "sending_domain_envelopes"
    ADD COLUMN "record_host" character varying NULL,
    ADD COLUMN "mx_exchanger" character varying NULL,
    ADD COLUMN "mail_from_mx_status" character varying NOT NULL DEFAULT 'unknown',
    ADD COLUMN "mail_from_spf_status" character varying NOT NULL DEFAULT 'unknown',
    ADD CONSTRAINT "sending_domain_envelopes_mail_from_mx_status_check" CHECK (mail_from_mx_status IN ('unknown', 'found', 'missing')) NOT VALID,
    ADD CONSTRAINT "sending_domain_envelopes_mail_from_spf_status_check" CHECK (mail_from_spf_status IN ('unknown', 'found', 'missing')) NOT VALID;

-- +goose Down
ALTER TABLE "sending_domain_envelopes"
    DROP COLUMN "mail_from_spf_status",
    DROP COLUMN "mail_from_mx_status",
    DROP COLUMN "mx_exchanger",
    DROP COLUMN "record_host";
