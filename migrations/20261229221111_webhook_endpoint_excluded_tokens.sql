-- +goose Up
-- create "webhook_endpoint_excluded_tokens" table
CREATE TABLE "webhook_endpoint_excluded_tokens" ("webhook_endpoint_id" bigint NOT NULL, "api_token_id" bigint NOT NULL, "workspace_id" bigint NOT NULL, PRIMARY KEY ("webhook_endpoint_id", "api_token_id"), CONSTRAINT "webhook_endpoint_excluded_toke_53e678f99819f725665dccc83aef46af" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "webhook_endpoint_excluded_tokens_api_token_id" FOREIGN KEY ("workspace_id", "api_token_id") REFERENCES "api_tokens" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "webhook_endpoint_excluded_tokens_webhook_endpoint_id" FOREIGN KEY ("workspace_id", "webhook_endpoint_id") REFERENCES "webhook_endpoints" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "webhookendpointexcludedtoken_workspace_id_api_token_id" to table: "webhook_endpoint_excluded_tokens"
CREATE INDEX "webhookendpointexcludedtoken_workspace_id_api_token_id" ON "webhook_endpoint_excluded_tokens" ("workspace_id", "api_token_id");
-- create index "webhookendpointexcludedtoken_workspace_id_webhook_endpoint_id" to table: "webhook_endpoint_excluded_tokens"
CREATE INDEX "webhookendpointexcludedtoken_workspace_id_webhook_endpoint_id" ON "webhook_endpoint_excluded_tokens" ("workspace_id", "webhook_endpoint_id");

-- +goose Down
-- reverse: create index "webhookendpointexcludedtoken_workspace_id_webhook_endpoint_id" to table: "webhook_endpoint_excluded_tokens"
DROP INDEX "webhookendpointexcludedtoken_workspace_id_webhook_endpoint_id";
-- reverse: create index "webhookendpointexcludedtoken_workspace_id_api_token_id" to table: "webhook_endpoint_excluded_tokens"
DROP INDEX "webhookendpointexcludedtoken_workspace_id_api_token_id";
-- reverse: create "webhook_endpoint_excluded_tokens" table
DROP TABLE "webhook_endpoint_excluded_tokens";
