-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "ad_spend_campaign_names" ON "ad_spend" ("workspace_id", "campaign_id", "campaign_name", "day");

-- +goose Down
DROP INDEX CONCURRENTLY "ad_spend_campaign_names";
