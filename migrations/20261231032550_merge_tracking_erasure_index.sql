-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY "engagement_tracking_consents_ws_erasure_contact" ON "engagement_tracking_consents" ("workspace_id", "erasure_contact_id");

-- +goose Down
DROP INDEX CONCURRENTLY "engagement_tracking_consents_ws_erasure_contact";
