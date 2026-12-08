-- +goose Up
-- A Template is its subject, preview text, style and document of Email blocks (ADR 0218); the
-- editor version goes. A row written in the former document keeps none of it (ADR 0200): "style"
-- is added NOT NULL over the table as it stands, which a database holding Templates refuses, and a
-- dev database is reseeded.
ALTER TABLE "email_templates" DROP COLUMN "editor_version", ADD COLUMN "preview_text" character varying NOT NULL DEFAULT '', ADD COLUMN "style" jsonb NOT NULL;

-- +goose Down
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" DROP COLUMN "style", DROP COLUMN "preview_text", ADD COLUMN "editor_version" character varying NULL;
