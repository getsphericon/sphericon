-- +goose Up
ALTER TABLE "contacts" VALIDATE CONSTRAINT "contacts_users_internal_contacts";

-- +goose Down
SELECT 1;
