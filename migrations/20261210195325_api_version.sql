-- +goose Up
-- modify "api_tokens" table
ALTER TABLE "api_tokens" ADD COLUMN "api_version" character varying NOT NULL DEFAULT '2026-12-10';
-- modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" ADD COLUMN "api_version" character varying NOT NULL DEFAULT '2026-12-10';

-- +goose Down
-- reverse: modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" DROP COLUMN "api_version";
-- reverse: modify "api_tokens" table
ALTER TABLE "api_tokens" DROP COLUMN "api_version";
