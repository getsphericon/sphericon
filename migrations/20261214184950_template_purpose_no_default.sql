-- +goose Up
-- modify "email_templates" table
ALTER TABLE "email_templates" ALTER COLUMN "purpose" DROP DEFAULT;

-- +goose Down
-- reverse: modify "email_templates" table
ALTER TABLE "email_templates" ALTER COLUMN "purpose" SET DEFAULT 'marketing';
