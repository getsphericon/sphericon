-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "broadcast_recipients" VALIDATE CONSTRAINT "broadcast_recipients_broadcast_variants_variant";
ALTER TABLE "broadcast_recipients" VALIDATE CONSTRAINT "broadcast_recipients_variant_id_owner";

-- +goose Down
-- A validated key stays valid: the down of 20261230134347_broadcast_split_test_keys.sql drops it.
SELECT 1;
