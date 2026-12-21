-- +goose Up
-- modify "sending_domain_envelopes" table
ALTER TABLE "sending_domain_envelopes" ADD COLUMN "mx_preference" bigint NULL, ADD COLUMN "spf_include" character varying NULL, ADD COLUMN "recommended_txt" character varying NULL;

-- +goose Down
-- reverse: modify "sending_domain_envelopes" table
ALTER TABLE "sending_domain_envelopes" DROP COLUMN "recommended_txt", DROP COLUMN "spf_include", DROP COLUMN "mx_preference";
