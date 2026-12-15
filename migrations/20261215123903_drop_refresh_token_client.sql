-- +goose Up
-- modify "oauth_refresh_tokens" table
ALTER TABLE "oauth_refresh_tokens" DROP COLUMN "client_id";

-- +goose Down
-- reverse: modify "oauth_refresh_tokens" table
ALTER TABLE "oauth_refresh_tokens" ADD COLUMN "client_id" bigint NOT NULL;
