-- +goose Up
-- A Template is its subject, preview text, style and document of Email blocks (ADR 0218); the
-- editor version goes. ent's diff adds "style" NOT NULL with no default, which a table with rows
-- refuses: the rows written before take the Brand kit's defaults (brandkits.Defaults), and the
-- default is dropped again, since every save writes the style.
ALTER TABLE "email_templates" DROP COLUMN "editor_version", ADD COLUMN "preview_text" character varying NOT NULL DEFAULT '', ADD COLUMN "style" jsonb NOT NULL DEFAULT '{"backgroundColor":"#ffffff","textColor":"#111827","accentColor":"#2563eb","buttonTextColor":"#ffffff","headingFont":"Arial, Helvetica, sans-serif","bodyFont":"Arial, Helvetica, sans-serif","buttonRadius":4}';
ALTER TABLE "email_templates" ALTER COLUMN "style" DROP DEFAULT;

-- +goose Down
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" DROP COLUMN "style", DROP COLUMN "preview_text", ADD COLUMN "editor_version" character varying NULL;
