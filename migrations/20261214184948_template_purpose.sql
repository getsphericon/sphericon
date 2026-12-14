-- +goose Up
-- modify "email_templates" table
ALTER TABLE "email_templates" ADD COLUMN "purpose" character varying NOT NULL DEFAULT 'marketing';

-- +goose Down
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" DROP COLUMN "purpose";
