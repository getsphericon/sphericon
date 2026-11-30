-- +goose Up
-- Store the message time used to order qualifying notices. Replace the reason check in
-- one transaction so concurrent inserts always see a complete set of allowed reasons.
ALTER TABLE "events" ADD COLUMN "email_run_at" timestamptz NULL;
ALTER TABLE "suppressions"
    DROP CONSTRAINT "suppressions_reason_check",
    ADD CONSTRAINT "suppressions_reason_check" CHECK (reason IN ('bounce', 'soft_bounce_run', 'complaint', 'manual')) NOT VALID;

-- +goose Down
ALTER TABLE "suppressions"
    DROP CONSTRAINT "suppressions_reason_check",
    ADD CONSTRAINT "suppressions_reason_check" CHECK (reason IN ('bounce', 'complaint', 'manual'));
ALTER TABLE "events" DROP COLUMN "email_run_at";
