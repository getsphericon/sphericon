-- +goose Up
ALTER TABLE "integrations" ADD COLUMN "connection_id" bigint NULL;

-- +goose Down
ALTER TABLE "integrations" DROP COLUMN "connection_id";
