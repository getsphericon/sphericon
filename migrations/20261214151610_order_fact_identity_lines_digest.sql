-- +goose Up
-- modify "order_fact_identities" table
ALTER TABLE "order_fact_identities" ADD COLUMN "lines_digest" character varying NULL;

-- +goose Down
-- reverse: modify "order_fact_identities" table
ALTER TABLE "order_fact_identities" DROP COLUMN "lines_digest";
