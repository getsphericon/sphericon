-- +goose Up
-- modify "brand_kits" table
ALTER TABLE "brand_kits" DROP COLUMN "footer_text", ADD COLUMN "footer" jsonb NULL;

-- +goose Down
-- reverse: modify "brand_kits" table
ALTER TABLE "brand_kits" DROP COLUMN "footer", ADD COLUMN "footer_text" character varying NOT NULL DEFAULT '';
