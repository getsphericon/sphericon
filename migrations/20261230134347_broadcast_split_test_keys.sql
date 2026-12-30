-- +goose Up
-- The owner key (ADR 0250) comes after the Workspace key: Postgres checks the foreign keys of a row in
-- the order they were made.
ALTER TABLE "broadcast_recipients" ADD CONSTRAINT "broadcast_recipients_broadcast_variants_variant" FOREIGN KEY ("workspace_id", "variant_id") REFERENCES "broadcast_variants" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (variant_id) NOT VALID;
ALTER TABLE "broadcast_recipients" ADD CONSTRAINT "broadcast_recipients_variant_id_owner" FOREIGN KEY ("workspace_id", "broadcast_id", "variant_id") REFERENCES "broadcast_variants" ("workspace_id", "broadcast_id", "id") ON UPDATE NO ACTION ON DELETE SET NULL (variant_id) NOT VALID;

-- +goose Down
ALTER TABLE "broadcast_recipients" DROP CONSTRAINT "broadcast_recipients_variant_id_owner";
ALTER TABLE "broadcast_recipients" DROP CONSTRAINT "broadcast_recipients_broadcast_variants_variant";
