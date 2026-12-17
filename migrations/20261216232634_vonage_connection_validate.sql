-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE "integrations" VALIDATE CONSTRAINT "integrations_connections_integrations";

-- +goose Down
SELECT 1;
