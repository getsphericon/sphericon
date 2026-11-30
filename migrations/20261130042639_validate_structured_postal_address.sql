-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "workspaces" VALIDATE CONSTRAINT "workspaces_postal_address_check";

-- +goose Down
