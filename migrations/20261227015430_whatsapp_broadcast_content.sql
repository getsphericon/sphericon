-- +goose Up
-- modify "broadcast_variants" table
ALTER TABLE "broadcast_variants" ADD COLUMN "whatsapp_content" jsonb NULL;

-- +goose Down
-- reverse: modify "broadcast_variants" table
ALTER TABLE "broadcast_variants" DROP COLUMN "whatsapp_content";
