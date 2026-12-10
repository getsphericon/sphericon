-- +goose NO TRANSACTION
-- +goose Up
-- create index "confirmation_workspace_id_created_at_id" to table: "confirmations"
CREATE INDEX CONCURRENTLY "confirmation_workspace_id_created_at_id" ON "confirmations" ("workspace_id", "created_at", "id");
-- create index "engagementtrackingconsent_workspace_id_created_at_id" to table: "engagement_tracking_consents"
CREATE INDEX CONCURRENTLY "engagementtrackingconsent_workspace_id_created_at_id" ON "engagement_tracking_consents" ("workspace_id", "created_at", "id");
-- create index "suppression_workspace_id_created_at_id" to table: "suppressions"
CREATE INDEX CONCURRENTLY "suppression_workspace_id_created_at_id" ON "suppressions" ("workspace_id", "created_at", "id");
-- create index "unsubscribe_workspace_id_created_at_id" to table: "unsubscribes"
CREATE INDEX CONCURRENTLY "unsubscribe_workspace_id_created_at_id" ON "unsubscribes" ("workspace_id", "created_at", "id");

-- +goose Down
-- reverse: create index "unsubscribe_workspace_id_created_at_id" to table: "unsubscribes"
DROP INDEX CONCURRENTLY "unsubscribe_workspace_id_created_at_id";
-- reverse: create index "suppression_workspace_id_created_at_id" to table: "suppressions"
DROP INDEX CONCURRENTLY "suppression_workspace_id_created_at_id";
-- reverse: create index "engagementtrackingconsent_workspace_id_created_at_id" to table: "engagement_tracking_consents"
DROP INDEX CONCURRENTLY "engagementtrackingconsent_workspace_id_created_at_id";
-- reverse: create index "confirmation_workspace_id_created_at_id" to table: "confirmations"
DROP INDEX CONCURRENTLY "confirmation_workspace_id_created_at_id";
