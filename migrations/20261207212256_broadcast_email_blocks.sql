-- +goose Up
-- An email Broadcast is its subject, preview text, style and document of Email blocks (ADR 0218);
-- the editor version goes. The columns are email's, unset on another Channel's row. A row written
-- in the former document keeps none of it (ADR 0200): a dev database is reseeded.
ALTER TABLE "broadcasts" DROP COLUMN "editor_version", ADD COLUMN "preview_text" character varying NULL, ADD COLUMN "style" jsonb NULL;

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP COLUMN "style", DROP COLUMN "preview_text", ADD COLUMN "editor_version" character varying NULL;
